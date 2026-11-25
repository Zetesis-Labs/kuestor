package servidor

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/ivaborrador"
	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
)

type ivaConfig struct {
	confirmarIntencion func(context.Context) error
	persona            borradoriva.Persona
	dir                func() (string, error)
	cliente            func(string, string) (*http.Client, error)
}

func serveBorradorIVA(w http.ResponseWriter, r *http.Request, root string, config ivaConfig, now func() time.Time) {
	w.Header().Set("Cache-Control", "no-store")
	if r.URL.Path == prefix+"iva/borrador/original" {
		if r.Method != http.MethodGet {
			reply(w, 405, "Método no admitido")
			return
		}
		data, err := ivaborrador.Original(root, r.URL.Query().Get("id"))
		if err != nil {
			reply(w, 404, "Borrador original no disponible")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Content-Disposition", `attachment; filename="borrador-iva.json"`)
		http.ServeContent(w, r, "borrador-iva.json", time.Time{}, bytes.NewReader(data))
		return
	}
	if r.URL.Path == prefix+"iva/borrador" {
		if r.Method != http.MethodGet {
			reply(w, 405, "Método no admitido")
			return
		}
		p := borradoriva.Periodo{Modelo: r.URL.Query().Get("modelo"), Ejercicio: r.URL.Query().Get("ejercicio"), Periodo: r.URL.Query().Get("periodo")}
		state, err := ivaborrador.Leer(root, p)
		if err != nil {
			reply(w, 400, err.Error())
			return
		}
		writeJSON(w, 200, state)
		return
	}
	if r.Method != http.MethodPost {
		reply(w, 405, "Método no admitido")
		return
	}
	if !fromPanel(r) {
		reply(w, 403, "Solo el panel puede solicitar o recoger borradores")
		return
	}
	var input struct {
		borradoriva.Periodo
		Contrasena             string `json:"contrasena"`
		IDSolicitud            string `json:"id_solicitud"`
		Nota                   string `json:"nota"`
		ComprobadoSinSolicitud bool   `json:"comprobado_sin_solicitud"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		reply(w, 400, "Petición inválida")
		return
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		reply(w, 400, "Petición inválida")
		return
	}

	if _, err := ivaborrador.Leer(root, input.Periodo); err != nil {
		reply(w, 400, err.Error())
		return
	}
	if !importing.TryLock() {
		reply(w, 409, "Hay otra operación en curso")
		return
	}
	defer importing.Unlock()
	if r.URL.Path == prefix+"iva/borrador/resolver" {
		state, err := ivaborrador.Resolver(root, input.Periodo, ivaborrador.Resolucion{Actor: ivaborrador.Actor(r.Context()), IDSolicitud: input.IDSolicitud, Nota: input.Nota, ComprobadoSinSolicitud: input.ComprobadoSinSolicitud}, now())
		if err != nil {
			reply(w, 409, err.Error())
			return
		}
		writeJSON(w, 200, state)
		return
	}
	if input.Contrasena == "" {
		reply(w, 400, "Falta la contraseña del certificado")
		return
	}
	if config.dir == nil {
		config.dir = lroeapi.Directorio
	}
	dir, err := config.dir()
	if err != nil {
		reply(w, 500, "No se pudo abrir la configuración del certificado")
		return
	}
	persona := config.persona
	if persona.NIF == "" {
		holder, err := lroeapi.Leer(dir)
		if err != nil || holder == nil {
			reply(w, 400, "Falta la identidad del obligado o su certificado")
			return
		}
		persona = borradoriva.Persona{NIF: holder.Obligado.NIF, NombreRazonSocial: holder.Obligado.Nombre, Apellido1: holder.Obligado.Apellido1, Apellido2: holder.Obligado.Apellido2}
	}
	if config.cliente == nil {
		config.cliente = lroeapi.ClienteConCertificado
	}
	client, err := config.cliente(dir, input.Contrasena)
	input.Contrasena = ""
	if err != nil {
		reply(w, 400, "No se pudo abrir el certificado: comprueba la contraseña y su vigencia")
		return
	}
	defer client.CloseIdleConnections()
	service := ivaborrador.Servicio{Cliente: client, Ahora: now, ConfirmarIntencion: config.confirmarIntencion}
	var state ivaborrador.Estado
	if strings.HasSuffix(r.URL.Path, "/solicitar") {
		simulation, err := calculoBorrador(root, input.Periodo)
		if err != nil {
			reply(w, 409, err.Error())
			return
		}
		state, err = service.Solicitar(r.Context(), root, input.Periodo, persona, simulation)
		if err != nil {
			reply(w, 409, err.Error())
			return
		}
	} else {
		state, err = service.Recoger(r.Context(), root, input.Periodo, persona, input.IDSolicitud)
		if err != nil {
			reply(w, 409, err.Error())
			return
		}
	}
	writeJSON(w, 200, state)
}

func calculoBorrador(root string, p borradoriva.Periodo) (modelos.Simulacion, error) {
	data, err := os.ReadFile(filepath.Join(root, "datos", "ejercicios", p.Ejercicio, "iva.json"))
	if err != nil {
		return modelos.Simulacion{}, fmt.Errorf("no hay cálculo de Kuestor para este ejercicio; actualiza el libro primero")
	}
	var year declaraciones.Year
	if err := json.Unmarshal(data, &year); err != nil {
		return modelos.Simulacion{}, fmt.Errorf("no se pudo leer el cálculo del ejercicio")
	}
	if p.Modelo == "390" && year.Anual.Simulacion390 != nil {
		return *year.Anual.Simulacion390, nil
	}
	for _, q := range year.Trimestres {
		if q.Trimestre == p.Periodo && q.Simulacion303 != nil {
			return *q.Simulacion303, nil
		}
	}
	return modelos.Simulacion{}, fmt.Errorf("no hay cálculo para este modelo y período")
}
