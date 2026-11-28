package servidor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/intracomunitarias"
	"github.com/Zetesis-Labs/kuestor/internal/vies"
)

type peticionVIES349 struct {
	Periodo        intracomunitarias.Periodo `json:"periodo"`
	Destino        string                    `json:"destino"`
	Pais           string                    `json:"pais"`
	NIFIVA         string                    `json:"nif_iva"`
	HuellaLibro    string                    `json:"huella_libro"`
	HuellaRevision string                    `json:"huella_revision"`
}

func identidadVIES349(pais, nif string) (string, string, error) {
	nif = strings.ToUpper(strings.Join(strings.Fields(nif), ""))
	if len(nif) > 2 {
		if p, n, err := vies.Normalizar(nif[:2], nif); err == nil {
			if strings.EqualFold(strings.TrimSpace(pais), "FR") && len(nif) == 11 && strings.Trim(nif[2:], "0123456789") == "" {
				return "", "", fmt.Errorf("identificador ambiguo: puede ser un número francés sin prefijo o un NIF-IVA completo de otro país; confirma la identidad en la factura y corrige el libro antes de consultar")
			}
			return p, n, nil
		}
	}
	return vies.Normalizar(pais, nif)
}

func completarVIES349(archivo archivo349, vista *vista349) {
	vista.VerificacionesVIES = map[string]vies.Resultado{}
	for _, consulta := range archivo.ConsultasVIES {
		vista.VerificacionesVIES[consulta.NIFIVA] = consulta
	}
	identidades := map[string]bool{}
	if p, n, err := vies.Normalizar("ES", vista.Declarante.NIF); err == nil {
		identidades[p+n] = true
	}
	for _, operacion := range vista.Borrador.Operaciones {
		identidades[operacion.NIFIVA] = true
	}
	for _, operador := range operadoresAdicionales349(vista.DatosModelo) {
		if p, n, err := identidadVIES349(operador.Pais, operador.NIFIVA); err == nil {
			identidades[p+n] = true
		}
	}
	nifs := make([]string, 0, len(identidades))
	for nif := range identidades {
		nifs = append(nifs, nif)
	}
	slices.Sort(nifs)
	for _, nif := range nifs {
		consulta, existe := vista.VerificacionesVIES[nif]
		codigo, mensaje := "", ""
		switch {
		case !existe:
			codigo, mensaje = "vies_sin_consulta", "Sin comprobación VIES guardada para "+nif+". Comprueba su validez actual y revisa por separado la situación en la fecha de la operación."
		case consulta.Estado == vies.NoDisponible:
			codigo, mensaje = "vies_no_disponible", "No se pudo comprobar "+nif+" en VIES. Una caída del servicio no significa que el número sea inválido."
		case consulta.Estado == vies.NoValido:
			codigo, mensaje = "vies_no_valido", "VIES no confirmó la validez de "+nif+" en la consulta del "+consulta.ConsultadoEl+". Revisa el número y la situación censal; no acredita su situación histórica."
		}
		if mensaje != "" {
			vista.Borrador.Avisos = append(vista.Borrador.Avisos, intracomunitarias.Aviso{Codigo: codigo, Mensaje: mensaje})
		}
	}
}

func serveVIES349(w http.ResponseWriter, r *http.Request, raiz string, identidad Identidad349,
	consultar func(context.Context, string, string) (vies.Resultado, error)) {
	if r.Method != http.MethodPost {
		reply(w, http.StatusMethodNotAllowed, "Consultar VIES requiere POST")
		return
	}
	if !fromPanel(r) {
		reply(w, http.StatusForbidden, "Solo el panel puede comprobar VIES")
		return
	}
	var peticion peticionVIES349
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&peticion); err != nil {
		reply(w, http.StatusBadRequest, "Petición VIES inválida")
		return
	}
	var sobrante any
	if err := decoder.Decode(&sobrante); !errors.Is(err, io.EOF) {
		reply(w, http.StatusBadRequest, "Solo se admite una petición VIES")
		return
	}
	if peticion.Periodo.Ejercicio < 2000 || peticion.Periodo.Ejercicio > 9999 || !codigoPeriodoVIES349(peticion.Periodo.Codigo) {
		reply(w, http.StatusBadRequest, "Período 349 inválido")
		return
	}
	libro, err := cargarLibro349(raiz)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	archivo, err := leerArchivo349(raiz)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	revision, err := huellaRevision349(archivo)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	if peticion.HuellaLibro != libro.Huella || peticion.HuellaRevision != revision {
		reply(w, http.StatusConflict, "El libro o las decisiones cambiaron; vuelve a cargar antes de consultar VIES")
		return
	}
	periodo := peticion.Periodo
	if guardado, ok := archivo.Periodos[clavePeriodo349(periodo)]; ok {
		periodo = guardado
	}
	vista, _, err := vista349Actual(raiz, libro, archivo, periodo, identidad)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	var pais, numero string
	switch peticion.Destino {
	case "declarante":
		if peticion.Pais != "" || peticion.NIFIVA != "" {
			reply(w, http.StatusBadRequest, "La identidad del declarante procede del obligado activo")
			return
		}
		pais, numero, err = vies.Normalizar("ES", identidad.NIF)
	case "operador":
		pais, numero, err = identidadVIES349(peticion.Pais, peticion.NIFIVA)
		if err == nil {
			existe := false
			coincide := func(p, n string) bool {
				pp, nn, e := identidadVIES349(p, n)
				return e == nil && pp == pais && nn == numero
			}
			for _, candidato := range vista.Borrador.Candidatos {
				existe = existe || coincide(candidato.Pais, candidato.NIFIVA)
			}
			for _, posible := range vista.Borrador.Posibles {
				existe = existe || coincide(posible.Pais, posible.NIFIVA)
			}
			for _, operador := range operadoresAdicionales349(vista.DatosModelo) {
				existe = existe || coincide(operador.Pais, operador.NIFIVA)
			}
			if !existe {
				reply(w, http.StatusBadRequest, "El operador no figura en el libro ni en los datos guardados del período")
				return
			}
		}
	default:
		err = fmt.Errorf("destino de consulta VIES desconocido")
	}
	if err != nil {
		reply(w, http.StatusBadRequest, err.Error())
		return
	}
	resultado, err := consultar(r.Context(), pais, numero)
	if err != nil {
		reply(w, http.StatusBadGateway, "No se pudo completar la consulta VIES")
		return
	}
	if resultado.Pais != pais || resultado.NIFIVA != pais+numero || (resultado.Estado != vies.Valido && resultado.Estado != vies.NoValido && resultado.Estado != vies.NoDisponible) {
		reply(w, http.StatusBadGateway, "Respuesta VIES incoherente; no se ha guardado")
		return
	}
	if _, err := time.Parse(time.RFC3339, resultado.ConsultadoEl); err != nil {
		reply(w, http.StatusBadGateway, "Respuesta VIES sin fecha de consulta; no se ha guardado")
		return
	}
	archivo.ConsultasVIES = append(archivo.ConsultasVIES, resultado)
	vista, _, err = vista349Actual(raiz, libro, archivo, periodo, identidad)
	if err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	if err := guardarArchivo349(raiz, archivo); err != nil {
		reply(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, vista)
}

func codigoPeriodoVIES349(codigo string) bool {
	return len(codigo) == 2 && (codigo >= "01" && codigo <= "12" && codigo[1] >= '0' && codigo[1] <= '9' || codigo[0] >= '1' && codigo[0] <= '4' && codigo[1] == 'T')
}

func operadoresAdicionales349(datos intracomunitarias.DatosModelo) []intracomunitarias.OperadorModelo {
	var operadores []intracomunitarias.OperadorModelo
	agregar := func(o intracomunitarias.DatosOperacion) {
		operadores = append(operadores, o.Operador)
		if o.Sustituto != nil {
			operadores = append(operadores, *o.Sustituto)
		}
	}
	for _, o := range datos.Operaciones {
		agregar(o.Datos)
	}
	for _, r := range datos.Rectificaciones {
		agregar(r.Original)
		agregar(r.Rectificada)
	}
	return operadores
}
