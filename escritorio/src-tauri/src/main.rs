#![cfg_attr(
    all(not(debug_assertions), target_os = "windows"),
    windows_subsystem = "windows"
)]

use std::{
    io::{BufRead, BufReader},
    process::{Child, Command, Stdio},
    sync::{
        atomic::{AtomicBool, Ordering},
        mpsc, Arc, Mutex,
    },
    time::{Duration, Instant},
};

use tauri::{
    path::BaseDirectory, webview::WebviewWindowBuilder, AppHandle, Manager, RunEvent, Url,
    WebviewUrl, WebviewWindow, WindowEvent,
};
use tauri_plugin_shell::ShellExt;

mod copias;
mod oidc;
mod registro;

struct Estado {
    iniciando: AtomicBool,
    copiando: AtomicBool,
    cerrando: AtomicBool,
    hijo: Mutex<Option<Child>>,
    oidc_intento: Arc<std::sync::atomic::AtomicU64>,
}

#[tauri::command]
async fn iniciar_local(
    app: AppHandle,
    ventana: WebviewWindow,
    cifrar_base: bool,
) -> Result<(), String> {
    comprobar_selector(&ventana)?;
    if cifrar_base && !es_primera_instalacion(&app)? {
        return Err("El cifrado solo se elige al crear la instalación.".into());
    }
    let estado = app.state::<Estado>();
    if estado.copiando.load(Ordering::Acquire) {
        return Err("Espera a que termine la copia.".into());
    }
    if estado.iniciando.swap(true, Ordering::AcqRel) {
        return Err("La instancia local ya se está abriendo.".into());
    }
    let tarea_app = app.clone();
    let resultado = tauri::async_runtime::spawn_blocking(move || {
        iniciar_local_bloqueante(&tarea_app, cifrar_base)
    })
    .await
    .map_err(|e| format!("No se pudo abrir la instancia local: {e}"));
    estado.iniciando.store(false, Ordering::Release);
    resultado?
}

fn iniciar_local_bloqueante(app: &AppHandle, cifrar_base: bool) -> Result<(), String> {
    let datos = app
        .path()
        .app_data_dir()
        .map_err(|e| format!("No se encontró la carpeta de datos: {e}"))?;
    let panel = app
        .path()
        .resolve("panel", BaseDirectory::Resource)
        .map_err(|e| format!("No se encontró el panel: {e}"))?;
    if !panel.join("index.html").is_file() {
        return Err("Falta el panel empaquetado de Kuestor.".into());
    }
    let plantilla_349 = app
        .path()
        .resolve("plantillas/YB34920.pdf", BaseDirectory::Resource)
        .map_err(|e| format!("No se encontró la plantilla del 349: {e}"))?;
    let plantilla_303 = app
        .path()
        .resolve("plantillas/YBIVA25B.PDF", BaseDirectory::Resource)
        .map_err(|e| format!("No se encontró la plantilla del 303: {e}"))?;
    let plantilla_390 = app
        .path()
        .resolve("plantillas/YBIVA25.PDF", BaseDirectory::Resource)
        .map_err(|e| format!("No se encontró la plantilla del 390: {e}"))?;
    if ![&plantilla_349, &plantilla_303, &plantilla_390]
        .iter()
        .all(|ruta| ruta.is_file())
    {
        return Err("Faltan plantillas oficiales en el paquete de Kuestor.".into());
    }

    let mut comando = app
        .shell()
        .sidecar("kuestor")
        .map_err(|e| format!("No se encontró el ejecutable de Kuestor: {e}"))?
        .args(["servir", "-escritorio"]);
    if cifrar_base {
        comando = comando.arg("-cifrar-base");
    }
    let mut comando: Command = comando.into();
    comando
        .env("KUESTOR_DATOS_ESCRITORIO", &datos)
        .env("KUESTOR_PANEL", &panel)
        .env("KUESTOR_PLANTILLA_349", &plantilla_349)
        .env("KUESTOR_PLANTILLA_IVA_303", &plantilla_303)
        .env("KUESTOR_PLANTILLA_IVA_390", &plantilla_390)
        .stdin(Stdio::piped())
        .stdout(Stdio::piped())
        .stderr(Stdio::piped());
    let mut hijo = comando
        .spawn()
        .map_err(|e| format!("No se pudo arrancar Kuestor: {e}"))?;
    let salida = hijo
        .stdout
        .take()
        .ok_or("No se pudo leer el arranque de Kuestor.")?;
    let errores = hijo
        .stderr
        .take()
        .ok_or("No se pudo leer el diagnóstico de Kuestor.")?;
    let diagnostico = Arc::new(Mutex::new(String::new()));
    let diagnostico_hilo = Arc::clone(&diagnostico);
    std::thread::spawn(move || {
        for linea in BufReader::new(errores).lines() {
            let Ok(linea) = linea else { break };
            if let Ok(mut texto) = diagnostico_hilo.lock() {
                if linea.len() < 1000 && !linea.contains("alta-local=") {
                    *texto = linea;
                }
            }
        }
    });
    let (enviar, recibir) = mpsc::channel();
    std::thread::spawn(move || {
        let mut lector = BufReader::new(salida);
        let mut linea = String::new();
        let resultado = lector.read_line(&mut linea).map(|_| linea);
        let _ = enviar.send(resultado);
        let _ = std::io::copy(&mut lector, &mut std::io::sink());
    });
    let direccion = match recibir.recv_timeout(Duration::from_secs(30)) {
        Ok(Ok(linea)) => linea,
        Ok(Err(error)) => {
            detener_hijo(app, hijo);
            return Err(format!(
                "No se pudo leer la dirección local: {error}. {}",
                ultimo_diagnostico(&diagnostico)
            ));
        }
        Err(_) => {
            detener_hijo(app, hijo);
            return Err(format!(
                "Kuestor no comunicó su dirección local en 30 segundos. {}",
                ultimo_diagnostico(&diagnostico)
            ));
        }
    };
    let url = match url_local(direccion.trim()) {
        Ok(url) => url,
        Err(error) => {
            detener_hijo(app, hijo);
            return Err(format!("{error} {}", ultimo_diagnostico(&diagnostico)));
        }
    };
    {
        let estado = app.state::<Estado>();
        let mut guardado = estado.hijo.lock().map_err(|e| e.to_string())?;
        *guardado = Some(hijo);
    }
    if let Err(error) = crear_ventana(app, url, None) {
        let hijo = app
            .state::<Estado>()
            .hijo
            .lock()
            .map_err(|e| e.to_string())?
            .take();
        if let Some(hijo) = hijo {
            detener_hijo(app, hijo);
        }
        return Err(error);
    }
    Ok(())
}

#[tauri::command]
async fn abrir_remoto(
    app: AppHandle,
    ventana: WebviewWindow,
    direccion: String,
) -> Result<(), String> {
    comprobar_selector(&ventana)?;
    let url = Url::parse(direccion.trim()).map_err(|_| "Introduce una dirección HTTPS válida.")?;
    if url.scheme() != "https"
        || url.host_str().is_none()
        || !url.username().is_empty()
        || url.password().is_some()
    {
        return Err("La dirección debe ser HTTPS y no incluir credenciales.".into());
    }
    let origen = url.origin().ascii_serialization();
    crear_ventana(&app, url, Some(origen))
}

fn url_local(direccion: &str) -> Result<Url, String> {
    let url =
        Url::parse(direccion).map_err(|_| "Kuestor comunicó una dirección local inválida.")?;
    if url.scheme() != "http"
        || url.host_str() != Some("127.0.0.1")
        || url.port().is_none()
        || url.path() != "/"
        || url.query().is_some()
        || url.username() != ""
        || url.password().is_some()
    {
        return Err("Kuestor comunicó una dirección fuera del bucle local.".into());
    }
    if let Some(fragmento) = url.fragment() {
        let Some(token) = fragmento.strip_prefix("alta-local=") else {
            return Err("Kuestor comunicó un fragmento local inesperado.".into());
        };
        if token.len() != 43
            || !token
                .bytes()
                .all(|b| b.is_ascii_alphanumeric() || b == b'-' || b == b'_')
        {
            return Err("Kuestor comunicó un token local inválido.".into());
        }
    }
    Ok(url)
}

fn comprobar_selector(ventana: &WebviewWindow) -> Result<(), String> {
    let url = ventana
        .url()
        .map_err(|_| "No se pudo comprobar la ventana.")?;
    let origen_local = (url.scheme() == "tauri" && url.host_str() == Some("localhost"))
        || (url.scheme() == "http" && url.host_str() == Some("tauri.localhost"));
    if ventana.label() != "selector"
        || !origen_local
        || url.path() != "/selector.html"
        || url.query().is_some()
        || url.fragment().is_some()
    {
        return Err("Esta ventana no puede elegir una instancia.".into());
    }
    Ok(())
}

#[tauri::command]
fn primera_instalacion(app: AppHandle, ventana: WebviewWindow) -> Result<bool, String> {
    comprobar_selector(&ventana)?;
    es_primera_instalacion(&app)
}

fn es_primera_instalacion(app: &AppHandle) -> Result<bool, String> {
    let datos = app
        .path()
        .app_data_dir()
        .map_err(|e| format!("No se encontró la carpeta de datos: {e}"))?;
    let existe_base = datos
        .join("kuestor.db")
        .try_exists()
        .map_err(|e| format!("No se pudo comprobar la base local: {e}"))?;
    let existe_llavero = datos
        .join("llavero.id")
        .try_exists()
        .map_err(|e| format!("No se pudo comprobar el llavero local: {e}"))?;
    Ok(!existe_base && !existe_llavero)
}

fn ultimo_diagnostico(diagnostico: &Arc<Mutex<String>>) -> String {
    diagnostico
        .lock()
        .map(|texto| texto.clone())
        .unwrap_or_default()
}

fn crear_ventana(app: &AppHandle, url: Url, origen_remoto: Option<String>) -> Result<(), String> {
    let mut constructor = WebviewWindowBuilder::new(app, "contenido", WebviewUrl::External(url));
    if let Some(origen) = origen_remoto {
        let aplicacion = app.clone();
        let intento = app.state::<Estado>().oidc_intento.clone();
        constructor = constructor.on_navigation(move |destino| {
            if oidc::es_ruta(destino, &origen, oidc::RUTA_INICIO) {
                oidc::comprobar(aplicacion.clone(), origen.clone());
                false
            } else if oidc::es_ruta(destino, &origen, oidc::RUTA_ABRIR) {
                oidc::iniciar(aplicacion.clone(), origen.clone(), intento.clone());
                false
            } else {
                true
            }
        });
    }
    constructor
        .title("Kuestor")
        .inner_size(1200.0, 820.0)
        .min_inner_size(780.0, 540.0)
        .build()
        .map_err(|e| format!("No se pudo abrir la ventana: {e}"))?;
    if let Some(selector) = app.get_webview_window("selector") {
        selector
            .close()
            .map_err(|e| format!("No se pudo cerrar el selector: {e}"))?;
    }
    Ok(())
}

const PLAZO_APAGADO: Duration = Duration::from_secs(35);

fn detener_hijo(app: &AppHandle, hijo: Child) -> bool {
    match esperar_hijo(hijo, PLAZO_APAGADO) {
        Ok(()) => true,
        Err(error) => {
            registro::anotar(app, &format!("apagado del servidor local: {error}"));
            false
        }
    }
}

fn esperar_hijo(mut hijo: Child, plazo: Duration) -> Result<(), String> {
    drop(hijo.stdin.take());
    let limite = Instant::now() + plazo;
    loop {
        match hijo.try_wait() {
            Ok(Some(estado)) if estado.success() => return Ok(()),
            Ok(Some(estado)) => return Err(format!("terminó con {estado}")),
            Err(error) => {
                return Err(format!(
                    "no se pudo saber si terminó ({error}) y {}",
                    detener_a_la_fuerza(&mut hijo)
                ));
            }
            Ok(None) if Instant::now() >= limite => {
                return Err(format!(
                    "no terminó en {} segundos y {}",
                    plazo.as_secs(),
                    detener_a_la_fuerza(&mut hijo)
                ));
            }
            Ok(None) => std::thread::sleep(Duration::from_millis(100)),
        }
    }
}

fn detener_a_la_fuerza(hijo: &mut Child) -> String {
    match (hijo.kill(), hijo.wait()) {
        (Ok(()), Ok(_)) => "se detuvo a la fuerza".to_string(),
        (Err(error), _) | (_, Err(error)) => format!("no se pudo detener: {error}"),
    }
}

fn cerrar(app: AppHandle) {
    let estado = app.state::<Estado>();
    estado.oidc_intento.fetch_add(1, Ordering::AcqRel);
    if estado.cerrando.swap(true, Ordering::AcqRel) {
        return;
    }
    std::thread::spawn(move || {
        let hijo = app
            .state::<Estado>()
            .hijo
            .lock()
            .unwrap_or_else(|envenenado| envenenado.into_inner())
            .take();
        let local = hijo.is_some();
        let limpio = hijo.is_none_or(|hijo| detener_hijo(&app, hijo));
        if local && limpio {
            copias::automatica(&app);
        } else if local {
            copias::anotar_fallo(
                &app,
                "el servidor local no se detuvo bien y no se hizo la copia",
            );
        }
        app.exit(if limpio { 0 } else { 1 });
    });
}

fn main() {
    tauri::Builder::default()
        .plugin(tauri_plugin_shell::init())
        .plugin(tauri_plugin_dialog::init())
        .manage(Estado {
            iniciando: AtomicBool::new(false),
            copiando: AtomicBool::new(false),
            cerrando: AtomicBool::new(false),
            hijo: Mutex::new(None),
            oidc_intento: Arc::new(std::sync::atomic::AtomicU64::new(0)),
        })
        .invoke_handler(tauri::generate_handler![
            iniciar_local,
            abrir_remoto,
            primera_instalacion,
            copias::estado_copias,
            copias::hacer_copia,
            copias::configurar_copias,
            copias::desactivar_copias,
            copias::elegir_copia,
            copias::restaurar_copia
        ])
        .on_window_event(|ventana, evento| {
            if ventana.label() == "contenido" {
                if let WindowEvent::CloseRequested { api, .. } = evento {
                    api.prevent_close();
                    let _ = ventana.hide();
                    cerrar(ventana.app_handle().clone());
                }
            }
        })
        .build(tauri::generate_context!())
        .expect("no se pudo preparar Kuestor Escritorio")
        .run(|app, evento| {
            if let RunEvent::ExitRequested { api, .. } = evento {
                if !app.state::<Estado>().cerrando.load(Ordering::Acquire)
                    && app.get_webview_window("contenido").is_some()
                {
                    api.prevent_exit();
                    cerrar(app.clone());
                }
            }
        });
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn solo_acepta_la_direccion_del_sidecar_local() {
        assert!(url_local(&format!(
            "http://127.0.0.1:34567/#alta-local={}",
            "A".repeat(43)
        ))
        .is_ok());
        for direccion in [
            "https://127.0.0.1:34567/",
            "http://localhost:34567/",
            "http://127.0.0.1/",
            "http://127.0.0.1:34567/otra",
            "http://127.0.0.1:34567/?x=1",
        ] {
            assert!(url_local(direccion).is_err(), "{direccion}");
        }
    }

    #[cfg(unix)]
    #[test]
    fn el_apagado_solo_es_bueno_si_el_servidor_termina_bien_y_a_tiempo() {
        let lanzar = |orden: &str| {
            Command::new("sh")
                .args(["-c", orden])
                .stdin(Stdio::piped())
                .spawn()
                .unwrap()
        };
        assert_eq!(
            esperar_hijo(lanzar("exit 0"), Duration::from_secs(5)),
            Ok(())
        );
        let fallo = esperar_hijo(lanzar("exit 3"), Duration::from_secs(5)).unwrap_err();
        assert!(fallo.contains("3"), "{fallo}");
        let fuera_de_plazo =
            esperar_hijo(lanzar("sleep 30"), Duration::from_millis(200)).unwrap_err();
        assert!(fuera_de_plazo.contains("a la fuerza"), "{fuera_de_plazo}");
    }
}
