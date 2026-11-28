(async (origen, accion, datos) => {
  if (location.origin !== origen) return;

  const rutaEntrada = "/acceso/oidc/entrar";
  function aviso(mensaje, reintentar = false) {
    let bloque = document.getElementById("kuestor-entrada-escritorio");
    if (!bloque) {
      bloque = document.createElement("p");
      bloque.id = "kuestor-entrada-escritorio";
      bloque.setAttribute("role", "status");
      const enlace = document.querySelector('a[href="/acceso/oidc/entrar"]');
      if (enlace) enlace.after(bloque);
      else document.body.prepend(bloque);
    }
    bloque.textContent = mensaje;
    if (reintentar) {
      const boton = document.createElement("button");
      boton.type = "button";
      boton.textContent = "Reintentar";
      boton.onclick = () => location.assign(origen + rutaEntrada);
      bloque.append(" ", boton);
    }
  }

  if (accion === "error") {
    aviso(datos, true);
    return;
  }
  try {
    if (accion === "comprobar") {
      const respuesta = await fetch(origen + "/acceso/oidc", {
        credentials: "same-origin", redirect: "error", cache: "no-store"
      });
      if (!respuesta.ok) throw new Error();
      const proveedor = await respuesta.json();
      if (proveedor.escritorio !== true) {
        aviso("Actualiza el servidor de Kuestor para entrar desde el navegador y volver a esta ventana. También puedes usar tu contraseña de Kuestor.");
        return;
      }
      aviso("Completa el acceso en el navegador. Esta ventana se abrirá al terminar.");
      location.assign(origen + "/acceso/oidc/escritorio/abrir");
    } else if (accion === "canjear") {
      const respuesta = await fetch(origen + "/acceso/oidc/escritorio/canjear", {
        method: "POST", credentials: "same-origin", redirect: "error",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(datos)
      });
      if (respuesta.status !== 204 && respuesta.status !== 200) throw new Error();
      location.replace(origen + "/");
    }
  } catch {
    aviso("No se pudo completar la entrada. Puedes volver a intentarlo.", true);
  }
})
