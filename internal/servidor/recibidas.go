package servidor

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func falloRecibida(w http.ResponseWriter, err error) {
	estado := http.StatusInternalServerError
	switch {
	case errors.Is(err, lroeapi.ErrConflictoRecibida):
		estado = http.StatusConflict
	case errors.Is(err, lroeapi.ErrRecibidaInvalida):
		estado = http.StatusBadRequest
	case errors.Is(err, os.ErrNotExist):
		estado = http.StatusNotFound
	}
	reply(w, estado, err.Error())
}

func serveRecibidas(w http.ResponseWriter, r *http.Request, root string, config lroeConfig, now func() time.Time, identidad Identidad349) {
	switch r.Method {
	case http.MethodGet:
		facturas, err := lroeapi.ListarRecibidas(root)
		if err != nil {
			falloRecibida(w, err)
			return
		}
		writeJSON(w, http.StatusOK, struct {
			Facturas []lroeapi.FacturaEntrada     `json:"facturas"`
			Opciones map[string]map[string]string `json:"opciones"`
		}{Facturas: facturas, Opciones: map[string]map[string]string{
			"Concepto":            lroe.Opciones("Concepto"),
			"BienAfectoIRPFYOIVA": lroe.Opciones("BienAfectoIRPFYOIVA"),
			"OperacionEnRecargoDeEquivalenciaORegimenSimplificado": lroe.Opciones("OperacionEnRecargoDeEquivalenciaORegimenSimplificado"),
		}})
	case http.MethodPost:
		if !fromPanel(r) {
			reply(w, http.StatusForbidden, "Solo el panel puede revisar facturas recibidas")
			return
		}
		var pedido struct {
			Accion string `json:"accion"`
			lroeapi.SolicitudRecibida
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&pedido); err != nil {
			reply(w, http.StatusBadRequest, "Revisión de factura inválida: "+err.Error())
			return
		}
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			reply(w, http.StatusBadRequest, "La petición debe contener una sola revisión de factura")
			return
		}
		var factura lroeapi.FacturaEntrada
		var err error
		switch pedido.Accion {
		case "guardar":
			factura, err = lroeapi.GuardarRecibida(root, pedido.SolicitudRecibida)
		case "preparar":
			dir, fallo := config.dir()
			if fallo != nil {
				falloRecibida(w, fallo)
				return
			}
			titular, fallo := lroeapi.Leer(dir)
			if fallo != nil {
				falloRecibida(w, fallo)
				return
			}
			if titular == nil {
				reply(w, http.StatusConflict, "Guarda el certificado antes de preparar el alta")
				return
			}
			if identidad.NIF != "" && identidad.NIF != titular.Obligado.NIF {
				reply(w, http.StatusConflict, "El certificado no corresponde al obligado activo")
				return
			}
			factura, err = lroeapi.PrepararRecibida(root, now(), titular.Obligado, pedido.SolicitudRecibida)
		default:
			reply(w, http.StatusBadRequest, "Elige guardar el borrador o preparar el alta")
			return
		}
		if err != nil {
			falloRecibida(w, err)
			return
		}
		if pedido.Accion == "preparar" {
			if err := config.regenerar(root); err != nil {
				reply(w, http.StatusInternalServerError, "El expediente se ha preparado, pero no se pudo actualizar el libro. Recarga la entrada de facturas antes de reintentarlo: "+err.Error())
				return
			}
		}
		writeJSON(w, http.StatusOK, factura)
	default:
		reply(w, http.StatusMethodNotAllowed, "Las facturas recibidas se leen con GET y se revisan con POST")
	}
}

func serveDocumentoRecibido(w http.ResponseWriter, r *http.Request, root string) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		reply(w, http.StatusMethodNotAllowed, "El documento se consulta con GET o HEAD")
		return
	}
	facturas, err := lroeapi.ListarRecibidas(root)
	if err != nil {
		falloRecibida(w, err)
		return
	}
	registradas := map[string]string{}
	for _, factura := range facturas {
		if factura.Estado == "documento_alterado" && r.URL.Path == prefix+factura.Ruta {
			reply(w, http.StatusConflict, "El PDF no coincide con el original de la factura; revisa la integridad de los documentos")
			return
		}
		registradas[factura.Ruta] = factura.Ruta
	}
	ruta, ok := ResolveRequest(r.URL.EscapedPath()[len(prefix):], registradas)
	if !ok {
		http.NotFound(w, r)
		return
	}
	file, err := openRegular(filepath.Join(root, filepath.FromSlash(ruta)))
	if err != nil {
		falloRecibida(w, err)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		falloRecibida(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, filepath.Base(ruta), info.ModTime(), file)
}
