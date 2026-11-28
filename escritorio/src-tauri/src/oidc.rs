use std::{
    io::{Read, Write},
    net::{TcpListener, TcpStream},
    sync::{
        atomic::{AtomicU64, Ordering},
        Arc,
    },
    time::{Duration, Instant},
};

use base64::{engine::general_purpose::URL_SAFE_NO_PAD, Engine};
use sha2::{Digest, Sha256};
use tauri::{AppHandle, Manager, Url};
use tauri_plugin_shell::ShellExt;

use crate::registro;

pub const RUTA_INICIO: &str = "/acceso/oidc/entrar";
pub const RUTA_ABRIR: &str = "/acceso/oidc/escritorio/abrir";
const TIEMPO_MAXIMO: Duration = Duration::from_secs(300);

pub fn es_ruta(destino: &Url, origen: &str, ruta: &str) -> bool {
    destino.origin().ascii_serialization() == origen
        && destino.path() == ruta
        && destino.query().is_none()
        && destino.fragment().is_none()
}

pub fn iniciar(app: AppHandle, origen: String, intento: Arc<AtomicU64>) {
    let actual = intento.fetch_add(1, Ordering::AcqRel) + 1;
    let listener = match TcpListener::bind(("127.0.0.1", 0)) {
        Ok(listener) => listener,
        Err(error) => {
            fallar(
                &app,
                &origen,
                &format!("no se pudo abrir el retorno local: {error}"),
                "No se pudo abrir el retorno local. Inténtalo de nuevo.",
            );
            return;
        }
    };
    let puerto = match listener.local_addr() {
        Ok(direccion) => direccion.port(),
        Err(error) => {
            fallar(
                &app,
                &origen,
                &format!("no se pudo leer el puerto del retorno local: {error}"),
                "No se pudo preparar el retorno local. Inténtalo de nuevo.",
            );
            return;
        }
    };
    let (estado, verificador) = match (token(), token()) {
        (Ok(estado), Ok(verificador)) => (estado, verificador),
        (Err(error), _) | (_, Err(error)) => {
            fallar(
                &app,
                &origen,
                &format!("no se pudieron generar los valores aleatorios: {error}"),
                "No se pudo preparar la entrada segura. Inténtalo de nuevo.",
            );
            return;
        }
    };
    let reto = URL_SAFE_NO_PAD.encode(Sha256::digest(verificador.as_bytes()));
    let mut url = match Url::parse(&format!("{origen}/acceso/oidc/escritorio")) {
        Ok(url) => url,
        Err(error) => {
            fallar(
                &app,
                &origen,
                &format!("dirección de entrada inválida: {error}"),
                "No se pudo preparar la entrada segura. Inténtalo de nuevo.",
            );
            return;
        }
    };
    url.query_pairs_mut()
        .append_pair("puerto", &puerto.to_string())
        .append_pair("estado", &estado)
        .append_pair("reto", &reto);
    std::thread::spawn(move || {
        if intento.load(Ordering::Acquire) != actual {
            return;
        }
        #[allow(deprecated)]
        if let Err(error) = app.shell().open(url.to_string(), None) {
            fallar(
                &app,
                &origen,
                &format!("no se pudo abrir el navegador del sistema: {error}"),
                "No se pudo abrir el navegador del sistema. Inténtalo de nuevo.",
            );
            return;
        }
        if let Err(error) = listener.set_nonblocking(true) {
            fallar(
                &app,
                &origen,
                &format!("no se pudo escuchar el retorno local: {error}"),
                "No se pudo escuchar el retorno local. Inténtalo de nuevo.",
            );
            return;
        }
        let limite = Instant::now() + TIEMPO_MAXIMO;
        let mut rechazo_anotado = false;
        while Instant::now() < limite && intento.load(Ordering::Acquire) == actual {
            match listener.accept() {
                Ok((mut conexion, _)) => {
                    let resultado = atender(&mut conexion, puerto, &estado);
                    if resultado.is_none() && !rechazo_anotado {
                        rechazo_anotado = true;
                        registro::anotar(&app, &format!("entrada OIDC con {origen}: el retorno local recibió una petición que no es la vuelta de esta entrada; se sigue esperando"));
                    }
                    if let Some(resultado) = resultado {
                        drop(listener);
                        if intento.load(Ordering::Acquire) != actual {
                            return;
                        }
                        match resultado {
                            Retorno::Codigo(codigo) => {
                                canjear(&app, &origen, &codigo, &verificador)
                            }
                            Retorno::Error(clase) => fallar(
                                &app,
                                &origen,
                                &format!("el servidor rechazó la entrada ({clase})"),
                                mensaje_error(clase),
                            ),
                        }
                        return;
                    }
                }
                Err(error) if error.kind() == std::io::ErrorKind::WouldBlock => {
                    std::thread::sleep(Duration::from_millis(40));
                }
                Err(error) => {
                    fallar(
                        &app,
                        &origen,
                        &format!("el retorno local dejó de estar disponible: {error}"),
                        "El retorno local dejó de estar disponible. Inténtalo de nuevo.",
                    );
                    return;
                }
            }
        }
        if intento.load(Ordering::Acquire) == actual {
            fallar(&app, &origen, &format!("sin retorno en {} segundos", TIEMPO_MAXIMO.as_secs()), "La entrada caducó. Inténtalo de nuevo o usa tu contraseña. Si el navegador mostró una página no encontrada, actualiza el servidor.");
        }
    });
}

fn token() -> Result<String, getrandom::Error> {
    let mut bytes = [0u8; 32];
    getrandom::fill(&mut bytes)?;
    Ok(URL_SAFE_NO_PAD.encode(bytes))
}

#[derive(Debug, PartialEq, Eq)]
enum Retorno {
    Codigo(String),
    Error(&'static str),
}

fn token_valido(valor: &str) -> bool {
    URL_SAFE_NO_PAD
        .decode(valor)
        .is_ok_and(|bytes| bytes.len() == 32 && URL_SAFE_NO_PAD.encode(bytes) == valor)
}

fn peticion_valida(peticion: &str, puerto: u16, estado: &str) -> Option<Retorno> {
    let mut lineas = peticion.split("\r\n");
    let primera = lineas.next()?;
    let partes: Vec<_> = primera.split(' ').collect();
    if partes.len() != 3
        || partes[0] != "GET"
        || partes[2] != "HTTP/1.1"
        || !partes[1].starts_with("/vuelta?")
    {
        return None;
    }
    let url = Url::parse(&format!("http://127.0.0.1:{puerto}{}", partes[1])).ok()?;
    if url.path() != "/vuelta" || url.fragment().is_some() {
        return None;
    }
    let mut host = 0;
    for linea in lineas {
        if linea.is_empty() {
            break;
        }
        let (nombre, valor) = linea.split_once(':')?;
        if nombre.eq_ignore_ascii_case("host") {
            host += 1;
            if valor.trim() != format!("127.0.0.1:{puerto}") {
                return None;
            }
        }
        if nombre.eq_ignore_ascii_case("transfer-encoding") {
            return None;
        }
        if nombre.eq_ignore_ascii_case("content-length") && valor.trim() != "0" {
            return None;
        }
    }
    if host != 1 {
        return None;
    }
    let pares: Vec<_> = url.query_pairs().collect();
    if pares.len() != 2
        || pares
            .iter()
            .filter(|(k, v)| k == "estado" && v == estado)
            .count()
            != 1
    {
        return None;
    }
    let segundo = pares.iter().find(|(k, _)| k != "estado")?;
    match segundo.0.as_ref() {
        "codigo" if token_valido(&segundo.1) => Some(Retorno::Codigo(segundo.1.to_string())),
        "error" => match segundo.1.as_ref() {
            "sin-cuenta" => Some(Retorno::Error("sin-cuenta")),
            "proveedor" => Some(Retorno::Error("proveedor")),
            "fallo" => Some(Retorno::Error("fallo")),
            _ => None,
        },
        _ => None,
    }
}

fn atender(conexion: &mut TcpStream, puerto: u16, estado: &str) -> Option<Retorno> {
    conexion.set_nonblocking(false).ok()?;
    conexion
        .set_write_timeout(Some(Duration::from_secs(2)))
        .ok()?;
    let plazo = Instant::now() + Duration::from_secs(2);
    let mut datos = Vec::with_capacity(512);
    let mut bloque = [0u8; 512];
    while datos.len() <= 4096 {
        let restante = plazo.checked_duration_since(Instant::now())?;
        conexion.set_read_timeout(Some(restante)).ok()?;
        match conexion.read(&mut bloque) {
            Ok(0) | Err(_) => break,
            Ok(n) => datos.extend_from_slice(&bloque[..n]),
        }
        if datos.windows(4).any(|ventana| ventana == b"\r\n\r\n") {
            break;
        }
    }
    let resultado = if datos.len() <= 4096 && datos.ends_with(b"\r\n\r\n") {
        std::str::from_utf8(&datos)
            .ok()
            .and_then(|texto| peticion_valida(texto, puerto, estado))
    } else {
        None
    };
    let (estado_http, cuerpo) = if resultado.is_some() {
        (
            "200 OK",
            "Puedes volver a Kuestor. Ya puedes cerrar esta pestaña.",
        )
    } else {
        ("400 Bad Request", "Retorno no válido.")
    };
    let respuesta = format!("HTTP/1.1 {estado_http}\r\nContent-Type: text/plain; charset=utf-8\r\nCache-Control: no-store\r\nContent-Security-Policy: default-src 'none'\r\nConnection: close\r\nContent-Length: {}\r\n\r\n{cuerpo}", cuerpo.len());
    let _ = conexion.write_all(respuesta.as_bytes());
    resultado
}

fn mensaje_error(clase: &str) -> &'static str {
    match clase {
        "sin-cuenta" => "Tu identidad del proveedor no está vinculada a un usuario de Kuestor. Puedes entrar con contraseña.",
        "proveedor" => "El proveedor de identidad no respondió correctamente. Inténtalo de nuevo o usa tu contraseña.",
        _ => "No se pudo completar la entrada. Inténtalo de nuevo o usa tu contraseña.",
    }
}

fn ventana_del_origen(app: &AppHandle, origen: &str) -> Option<tauri::WebviewWindow> {
    let ventana = app.get_webview_window("contenido")?;
    let url = ventana.url().ok()?;
    (url.origin().ascii_serialization() == origen).then_some(ventana)
}

fn actuar_en_ventana(app: &AppHandle, origen: &str, accion: &str, datos: serde_json::Value) {
    let Some(ventana) = ventana_del_origen(app, origen) else {
        registro::anotar(
            app,
            &format!(
                "entrada OIDC con {origen}: ya no hay ventana de ese servidor para «{accion}»"
            ),
        );
        return;
    };
    let argumentos = serde_json::json!([origen, accion, datos]);
    let script = format!(
        "{}.apply(null, {})",
        include_str!("oidc-ventana.js").trim(),
        argumentos
    );
    if accion != "comprobar" {
        let _ = ventana.set_focus();
    }
    if let Err(error) = ventana.eval(script) {
        registro::anotar(
            app,
            &format!("entrada OIDC con {origen}: la ventana no ejecutó «{accion}»: {error}"),
        );
    }
}

pub fn comprobar(app: AppHandle, origen: String) {
    std::thread::spawn(move || {
        actuar_en_ventana(&app, &origen, "comprobar", serde_json::Value::Null)
    });
}

fn fallar(app: &AppHandle, origen: &str, detalle: &str, mensaje: &str) {
    registro::anotar(app, &format!("entrada OIDC con {origen}: {detalle}"));
    actuar_en_ventana(app, origen, "error", serde_json::json!(mensaje));
}

fn canjear(app: &AppHandle, origen: &str, codigo: &str, verificador: &str) {
    actuar_en_ventana(
        app,
        origen,
        "canjear",
        serde_json::json!({"codigo":codigo, "verificador":verificador}),
    );
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn intercepta_solo_la_ruta_exacta_en_el_origen_elegido() {
        let origen = "https://kuestor.ejemplo";
        assert!(es_ruta(
            &Url::parse("https://kuestor.ejemplo/acceso/oidc/entrar").unwrap(),
            origen,
            RUTA_INICIO
        ));
        for destino in [
            "https://otro.ejemplo/acceso/oidc/entrar",
            "http://kuestor.ejemplo/acceso/oidc/entrar",
            "https://kuestor.ejemplo/acceso/oidc/entrar/",
            "https://kuestor.ejemplo/acceso/oidc/entrar?x=1",
            "https://kuestor.ejemplo/acceso/oidc/entrar#x",
        ] {
            assert!(
                !es_ruta(&Url::parse(destino).unwrap(), origen, RUTA_INICIO),
                "{destino}"
            );
        }
    }

    #[test]
    fn callback_invalido_no_consume_el_intento() {
        let estado = URL_SAFE_NO_PAD.encode([7u8; 32]);
        let codigo = URL_SAFE_NO_PAD.encode([8u8; 32]);
        let valido = format!(
            "GET /vuelta?estado={estado}&codigo={codigo} HTTP/1.1\r\nHost: 127.0.0.1:43210\r\n\r\n"
        );
        assert_eq!(
            peticion_valida(&valido, 43210, &estado),
            Some(Retorno::Codigo(codigo))
        );
        for invalido in [
            valido.replace("GET ", "POST "),
            valido.replace("127.0.0.1:43210", "evil.example"),
            valido.replace(&estado, "otro"),
            valido.replace("/vuelta?", "/otra?"),
            valido.replace("&codigo=", "&codigo=mal&codigo="),
        ] {
            assert_eq!(peticion_valida(&invalido, 43210, &estado), None);
        }
        assert!(peticion_valida(&valido, 43210, &estado).is_some());
    }
}
