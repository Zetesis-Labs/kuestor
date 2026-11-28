use std::{
    fs::{self, OpenOptions},
    io::Write,
    path::Path,
};

use tauri::{AppHandle, Manager};
use time::{format_description::well_known::Rfc3339, OffsetDateTime};

const NOMBRE: &str = "kuestor.log";
const TAMANO_MAXIMO: u64 = 1024 * 1024;

pub fn anotar(app: &AppHandle, texto: &str) {
    let linea = texto.replace(['\r', '\n'], " ");
    eprintln!("kuestor: {linea}");
    match app.path().app_log_dir() {
        Ok(carpeta) => {
            if let Err(error) = escribir(&carpeta, &linea) {
                eprintln!(
                    "kuestor: no se pudo escribir en {}: {error}",
                    carpeta.display()
                );
            }
        }
        Err(error) => eprintln!("kuestor: no se encontró la carpeta de registros: {error}"),
    }
}

fn escribir(carpeta: &Path, linea: &str) -> std::io::Result<()> {
    fs::create_dir_all(carpeta)?;
    let ruta = carpeta.join(NOMBRE);
    let mut aviso = None;
    if fs::metadata(&ruta).is_ok_and(|datos| datos.len() > TAMANO_MAXIMO) {
        if let Err(error) = fs::rename(&ruta, carpeta.join(format!("{NOMBRE}.1"))) {
            aviso = Some(format!(
                "no se pudo apartar el registro lleno, se vacía: {error}"
            ));
        }
    }
    let mut opciones = OpenOptions::new();
    opciones.create(true);
    if aviso.is_some() {
        opciones.write(true).truncate(true);
    } else {
        opciones.append(true);
    }
    #[cfg(unix)]
    {
        use std::os::unix::fs::OpenOptionsExt;
        opciones.mode(0o600);
    }
    let momento = OffsetDateTime::now_utc()
        .format(&Rfc3339)
        .unwrap_or_else(|_| "sin hora".into());
    let mut fichero = opciones.open(&ruta)?;
    if let Some(aviso) = aviso {
        writeln!(fichero, "{momento} {aviso}")?;
    }
    writeln!(fichero, "{momento} {linea}")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn anota_una_linea_por_suceso_y_aparta_el_registro_lleno() {
        let carpeta = std::env::temp_dir().join(format!("kuestor-registro-{}", std::process::id()));
        let _ = fs::remove_dir_all(&carpeta);
        escribir(&carpeta, "primero").unwrap();
        escribir(&carpeta, "segundo").unwrap();
        let texto = fs::read_to_string(carpeta.join(NOMBRE)).unwrap();
        assert_eq!(texto.lines().count(), 2);
        assert!(texto
            .lines()
            .all(|linea| linea.ends_with("primero") || linea.ends_with("segundo")));
        fs::write(carpeta.join(NOMBRE), vec![b'x'; TAMANO_MAXIMO as usize + 1]).unwrap();
        escribir(&carpeta, "tercero").unwrap();
        assert!(fs::read_to_string(carpeta.join(NOMBRE))
            .unwrap()
            .ends_with("tercero\n"));
        assert!(carpeta.join(format!("{NOMBRE}.1")).is_file());
        fs::remove_dir_all(&carpeta).unwrap();
    }

    #[test]
    fn si_no_puede_apartar_el_registro_lo_vacia_y_lo_dice() {
        let carpeta =
            std::env::temp_dir().join(format!("kuestor-registro-bloqueado-{}", std::process::id()));
        let _ = fs::remove_dir_all(&carpeta);
        fs::create_dir_all(carpeta.join(format!("{NOMBRE}.1")).join("ocupado")).unwrap();
        fs::write(carpeta.join(NOMBRE), vec![b'x'; TAMANO_MAXIMO as usize + 1]).unwrap();
        escribir(&carpeta, "sigue").unwrap();
        let texto = fs::read_to_string(carpeta.join(NOMBRE)).unwrap();
        let lineas: Vec<_> = texto.lines().collect();
        assert_eq!(lineas.len(), 2, "{texto}");
        assert!(lineas[0].contains("no se pudo apartar el registro lleno"));
        assert!(lineas[1].ends_with("sigue"));
        fs::remove_dir_all(&carpeta).unwrap();
    }
}
