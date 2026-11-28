use std::{
    io::{Read, Write},
    path::PathBuf,
    process::{Child, Command, ExitStatus, Stdio},
    sync::atomic::Ordering,
    time::{Duration, Instant},
};

use serde_json::Value;
use tauri::{AppHandle, Manager, WebviewWindow};
use tauri_plugin_dialog::DialogExt;
use tauri_plugin_shell::ShellExt;

use crate::{comprobar_selector, registro, Estado};

const PLAZO_AUTOMATICA: Duration = Duration::from_secs(30 * 60);

fn orden(app: &AppHandle, argumentos: &[&str]) -> Result<Command, String> {
    let datos = app
        .path()
        .app_data_dir()
        .map_err(|e| format!("No se encontró la carpeta de datos: {e}"))?;
    let mut comando: Command = app
        .shell()
        .sidecar("kuestor")
        .map_err(|e| format!("No se encontró el ejecutable de Kuestor: {e}"))?
        .args(["copia"])
        .args(argumentos)
        .args(["-escritorio"])
        .into();
    comando
        .env("KUESTOR_DATOS_ESCRITORIO", &datos)
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped());
    Ok(comando)
}

fn ejecutar(
    app: &AppHandle,
    argumentos: &[&str],
    contrasena: Option<&str>,
    plazo: Option<Duration>,
) -> Result<Value, String> {
    let mut hijo = orden(app, argumentos)?
        .spawn()
        .map_err(|e| format!("No se pudo arrancar Kuestor: {e}"))?;
    let entrada = hijo.stdin.take();
    let escrito = match (entrada, contrasena) {
        (Some(mut entrada), Some(contrasena)) => entrada
            .write_all(contrasena.as_bytes())
            .and_then(|()| entrada.write_all(b"\n")),
        _ => Ok(()),
    };
    let mut salida = hijo
        .stdout
        .take()
        .ok_or("No se pudo leer la respuesta de Kuestor.")?;
    let mut errores = hijo
        .stderr
        .take()
        .ok_or("No se pudo leer el diagnóstico de Kuestor.")?;
    let lector = std::thread::spawn(move || {
        let mut texto = String::new();
        salida.read_to_string(&mut texto).map(|_| texto)
    });
    let diagnostico = std::thread::spawn(move || {
        let mut texto = String::new();
        let _ = errores.read_to_string(&mut texto);
        texto
    });
    let estado = esperar(&mut hijo, plazo);
    let respuesta = lector
        .join()
        .map_err(|_| "Falló la lectura de la respuesta de Kuestor.")?;
    let diagnostico = diagnostico.join().unwrap_or_default();
    interpretar(estado?, respuesta, escrito, &diagnostico)
}

fn interpretar(
    estado: ExitStatus,
    respuesta: std::io::Result<String>,
    escrito: std::io::Result<()>,
    diagnostico: &str,
) -> Result<Value, String> {
    let ultima = diagnostico
        .lines()
        .rev()
        .find(|linea| !linea.trim().is_empty())
        .unwrap_or("")
        .to_string();
    let texto = respuesta.map_err(|e| format!("No se pudo leer la respuesta de Kuestor: {e}"))?;
    let valor: Option<Value> = serde_json::from_str(texto.trim()).ok();
    if let Some(error) = valor
        .as_ref()
        .and_then(|v| v.get("error"))
        .and_then(Value::as_str)
    {
        return Err(primera_mayuscula(error));
    }
    match (estado.success(), valor, escrito) {
        (true, Some(valor), _) => Ok(valor),
        (_, _, Err(error)) => Err(format!(
            "Kuestor no recibió la contraseña ({error}). {ultima}"
        )),
        _ => Err(format!(
            "Kuestor terminó con {estado} sin una respuesta legible. {ultima}"
        )),
    }
}

fn primera_mayuscula(texto: &str) -> String {
    let mut letras = texto.chars();
    match letras.next() {
        Some(primera) => primera.to_uppercase().chain(letras).collect(),
        None => String::new(),
    }
}

fn esperar(hijo: &mut Child, plazo: Option<Duration>) -> Result<ExitStatus, String> {
    let limite = plazo.map(|plazo| Instant::now() + plazo);
    loop {
        match hijo.try_wait() {
            Ok(Some(estado)) => return Ok(estado),
            Ok(None) if limite.is_some_and(|limite| Instant::now() >= limite) => {
                let _ = hijo.kill();
                let _ = hijo.wait();
                return Err(format!(
                    "La copia no terminó en {} minutos y se detuvo.",
                    plazo.map_or(0, |plazo| plazo.as_secs() / 60)
                ));
            }
            Ok(None) => std::thread::sleep(Duration::from_millis(100)),
            Err(error) => {
                let _ = hijo.kill();
                return Err(format!("No se pudo saber si la copia terminó: {error}"));
            }
        }
    }
}

struct Ocupado<'a>(&'a Estado);

impl<'a> Ocupado<'a> {
    fn tomar(estado: &'a Estado) -> Result<Self, String> {
        if estado.iniciando.load(Ordering::Acquire) {
            return Err("La instancia local se está abriendo.".into());
        }
        if estado.copiando.swap(true, Ordering::AcqRel) {
            return Err("Ya hay una copia en marcha.".into());
        }
        Ok(Self(estado))
    }
}

impl Drop for Ocupado<'_> {
    fn drop(&mut self) {
        self.0.copiando.store(false, Ordering::Release);
    }
}

async fn en_segundo_plano<T: Send + 'static>(
    app: AppHandle,
    tarea: impl FnOnce(&AppHandle) -> Result<T, String> + Send + 'static,
) -> Result<T, String> {
    tauri::async_runtime::spawn_blocking(move || {
        let estado = app.state::<Estado>();
        let _ocupado = Ocupado::tomar(&estado)?;
        tarea(&app)
    })
    .await
    .map_err(|e| format!("La copia se interrumpió: {e}"))?
}

fn ruta_texto(ruta: PathBuf) -> Result<String, String> {
    ruta.into_os_string()
        .into_string()
        .map_err(|_| "La ruta elegida tiene caracteres que Kuestor no puede usar.".to_string())
}

fn elegida(ruta: Option<tauri_plugin_dialog::FilePath>) -> Result<Option<String>, String> {
    match ruta {
        None => Ok(None),
        Some(ruta) => ruta
            .into_path()
            .map_err(|e| format!("La ruta elegida no es una ruta local: {e}"))
            .and_then(ruta_texto)
            .map(Some),
    }
}

fn nombre_valido(nombre: &str) -> &str {
    let valido = !nombre.is_empty()
        && nombre.ends_with(".age")
        && nombre
            .chars()
            .all(|c| c.is_ascii_alphanumeric() || matches!(c, '-' | '_' | '.'));
    if valido {
        nombre
    } else {
        "kuestor-copia.age"
    }
}

#[tauri::command]
pub async fn estado_copias(app: AppHandle, ventana: WebviewWindow) -> Result<Value, String> {
    comprobar_selector(&ventana)?;
    tauri::async_runtime::spawn_blocking(move || ejecutar(&app, &["estado"], None, None))
        .await
        .map_err(|e| format!("No se pudo consultar las copias: {e}"))?
}

#[tauri::command]
pub async fn hacer_copia(
    app: AppHandle,
    ventana: WebviewWindow,
    contrasena: String,
    nombre: String,
) -> Result<Option<Value>, String> {
    comprobar_selector(&ventana)?;
    en_segundo_plano(app, move |app| {
        let destino = elegida(
            app.dialog()
                .file()
                .set_title("Guardar la copia de Kuestor")
                .set_file_name(nombre_valido(&nombre))
                .add_filter("Copia de Kuestor", &["age"])
                .blocking_save_file(),
        )?;
        let Some(destino) = destino else {
            return Ok(None);
        };
        ejecutar(
            app,
            &["crear", "-destino", &destino],
            Some(&contrasena),
            None,
        )
        .map(Some)
    })
    .await
}

#[tauri::command]
pub async fn configurar_copias(
    app: AppHandle,
    ventana: WebviewWindow,
    contrasena: String,
) -> Result<Option<Value>, String> {
    comprobar_selector(&ventana)?;
    en_segundo_plano(app, move |app| {
        let carpeta = elegida(
            app.dialog()
                .file()
                .set_title("Carpeta de las copias automáticas")
                .blocking_pick_folder(),
        )?;
        let Some(carpeta) = carpeta else {
            return Ok(None);
        };
        ejecutar(
            app,
            &["configurar", "-carpeta", &carpeta],
            Some(&contrasena),
            None,
        )
        .map(Some)
    })
    .await
}

#[tauri::command]
pub async fn desactivar_copias(app: AppHandle, ventana: WebviewWindow) -> Result<Value, String> {
    comprobar_selector(&ventana)?;
    en_segundo_plano(app, |app| {
        ejecutar(app, &["configurar", "-desactivar"], None, None)
    })
    .await
}

#[tauri::command]
pub async fn elegir_copia(
    app: AppHandle,
    ventana: WebviewWindow,
) -> Result<Option<String>, String> {
    comprobar_selector(&ventana)?;
    tauri::async_runtime::spawn_blocking(move || {
        elegida(
            app.dialog()
                .file()
                .set_title("Copia de Kuestor que se restaura")
                .add_filter("Copia de Kuestor", &["age"])
                .blocking_pick_file(),
        )
    })
    .await
    .map_err(|e| format!("No se pudo elegir la copia: {e}"))?
}

#[tauri::command]
pub async fn restaurar_copia(
    app: AppHandle,
    ventana: WebviewWindow,
    origen: String,
    contrasena: String,
    cifrar_base: bool,
) -> Result<Value, String> {
    comprobar_selector(&ventana)?;
    en_segundo_plano(app, move |app| {
        let mut argumentos = vec!["restaurar", "-origen", origen.as_str()];
        if cifrar_base {
            argumentos.push("-cifrar-base");
        }
        ejecutar(app, &argumentos, Some(&contrasena), None)
    })
    .await
}

pub fn automatica(app: &AppHandle) {
    match ejecutar(app, &["automatica"], None, Some(PLAZO_AUTOMATICA)) {
        Ok(resultado) => {
            if let Some(fichero) = resultado.pointer("/copia/fichero").and_then(Value::as_str) {
                registro::anotar(app, &format!("copia automática en {fichero}"));
            }
            if let Some(aviso) = resultado.get("aviso").and_then(Value::as_str) {
                registro::anotar(app, &format!("copia automática: {aviso}"));
            }
        }
        Err(error) => anotar_fallo(app, &error),
    }
}

pub fn anotar_fallo(app: &AppHandle, motivo: &str) {
    registro::anotar(app, &format!("copia automática fallida: {motivo}"));
    let motivo = motivo.replace(['\r', '\n'], " ");
    if let Err(error) = ejecutar(
        app,
        &["anotar-fallo"],
        Some(&motivo),
        Some(Duration::from_secs(30)),
    ) {
        registro::anotar(
            app,
            &format!("no se pudo anotar el fallo de la copia automática para la primera pantalla: {error}"),
        );
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[cfg(unix)]
    fn estado(codigo: i32) -> ExitStatus {
        use std::os::unix::process::ExitStatusExt;
        ExitStatus::from_raw(codigo << 8)
    }

    #[cfg(unix)]
    #[test]
    fn el_error_de_kuestor_llega_tal_cual_y_sin_respuesta_se_cita_el_diagnostico() {
        let fallo = interpretar(
            estado(1),
            Ok("{\"error\":\"la contraseña no abre esta copia\"}\n".into()),
            Ok(()),
            "",
        );
        assert_eq!(fallo, Err("La contraseña no abre esta copia".into()));
        let roto = interpretar(
            estado(2),
            Ok(String::new()),
            Ok(()),
            "goose: ok\npanic: algo\n",
        );
        assert!(roto.unwrap_err().contains("panic: algo"));
        let bien = interpretar(estado(0), Ok("{\"hecha\":true}".into()), Ok(()), "");
        assert_eq!(bien.unwrap()["hecha"], Value::Bool(true));
    }

    #[test]
    fn el_nombre_propuesto_no_puede_salir_de_la_carpeta_elegida() {
        assert_eq!(
            nombre_valido("kuestor-20261128-213000.age"),
            "kuestor-20261128-213000.age"
        );
        for nombre in ["../fuera.age", "a/b.age", "copia.zip", ""] {
            assert_eq!(nombre_valido(nombre), "kuestor-copia.age", "{nombre}");
        }
    }
}
