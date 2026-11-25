package servidor

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	archivo "github.com/Zetesis-Labs/kuestor/internal/expedientedeclaracion"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/declaraciones"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/modelos"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo303"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo390"
)

const (
	rutaPreparacionIVA     = "asistencia/modelos-iva.json"
	ejercicioAcreditado303 = 2026
	ejercicioAcreditado390 = 2025
)

func ejercicioAcreditadoIVA(modelo string, ejercicio int) bool {
	return modelo == "303" && ejercicio == ejercicioAcreditado303 || modelo == "390" && ejercicio == ejercicioAcreditado390
}

var importeManualIVA = regexp.MustCompile(`^-?\d+\.\d{2}$`)

type manualIVA struct {
	Casilla    string `json:"casilla"`
	Importe    string `json:"importe"`
	Referencia string `json:"referencia"`
	Motivo     string `json:"motivo"`
}

type datosPreparacionIVA struct {
	CodigoPostal           string      `json:"codigo_postal"`
	Telefono               string      `json:"telefono"`
	Correo                 string      `json:"correo"`
	ActividadTipo          string      `json:"actividad_tipo"`
	ActividadEpigrafe      string      `json:"actividad_epigrafe"`
	ActividadDescripcion   string      `json:"actividad_descripcion"`
	FechaAlta              string      `json:"fecha_alta"`
	RegimenGeneralRevisado bool        `json:"regimen_general_revisado"`
	Fuente                 string      `json:"fuente"`
	Resultado              string      `json:"resultado"`
	IBAN                   string      `json:"iban"`
	SinExistencias         bool        `json:"sin_existencias"`
	Manuales               []manualIVA `json:"manuales"`
}

type peticionPreparacionIVA struct {
	Modelo    string              `json:"modelo"`
	Ejercicio int                 `json:"ejercicio"`
	Periodo   string              `json:"periodo"`
	Huella    string              `json:"huella"`
	Datos     datosPreparacionIVA `json:"datos"`
}

type vistaPreparacionIVA struct {
	Modelo      string              `json:"modelo"`
	Ejercicio   int                 `json:"ejercicio"`
	Periodo     string              `json:"periodo"`
	Huella      string              `json:"huella"`
	Datos       datosPreparacionIVA `json:"datos"`
	Errores     []string            `json:"errores"`
	Avisos      []string            `json:"avisos"`
	Exportable  bool                `json:"exportable"`
	Motor       string              `json:"motor"`
	Declaracion json.RawMessage     `json:"declaracion,omitempty"`
	Simulacion  modelos.Simulacion  `json:"simulacion"`
}

type archivoPreparacionesIVA struct {
	Version  int                            `json:"version"`
	Periodos map[string]datosPreparacionIVA `json:"periodos"`
}

func clavePreparacionIVA(modelo string, ejercicio int, periodo string) (string, error) {
	if ejercicio < 2000 || ejercicio > 9999 {
		return "", fmt.Errorf("ejercicio inválido")
	}
	if modelo == "303" && (periodo == "1T" || periodo == "2T" || periodo == "3T") || modelo == "390" && periodo == "ANUAL" {
		return modelo + "|" + strconv.Itoa(ejercicio) + "|" + periodo, nil
	}
	return "", fmt.Errorf("modelo o período no admitido")
}

func leerPreparacionesIVA(root string) (archivoPreparacionesIVA, string, error) {
	estado := archivoPreparacionesIVA{Version: 1, Periodos: map[string]datosPreparacionIVA{}}
	b, err := os.ReadFile(filepath.Join(root, rutaPreparacionIVA))
	if errors.Is(err, os.ErrNotExist) {
		h := sha256.Sum256([]byte("ausente:" + rutaPreparacionIVA))
		return estado, hex.EncodeToString(h[:]), nil
	}
	if err != nil {
		return estado, "", err
	}
	dec := json.NewDecoder(strings.NewReader(string(b)))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&estado); err != nil {
		return estado, "", fmt.Errorf("preparación IVA corrupta: %w", err)
	}
	var resto any
	if err := dec.Decode(&resto); err != io.EOF {
		return estado, "", fmt.Errorf("preparación IVA con datos adicionales")
	}
	if estado.Version != 1 || estado.Periodos == nil {
		return estado, "", fmt.Errorf("versión de preparación IVA no admitida")
	}
	h := sha256.Sum256(b)
	return estado, hex.EncodeToString(h[:]), nil
}

func guardarPreparacionesIVA(root string, estado archivoPreparacionesIVA) error {
	ruta := filepath.Join(root, rutaPreparacionIVA)
	if err := os.MkdirAll(filepath.Dir(ruta), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(estado, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(ruta), ".modelos-iva-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err := f.Chmod(0600); err != nil {
		f.Close()
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), ruta)
}

func centimosManualIVA(texto string) (int64, error) {
	if !importeManualIVA.MatchString(texto) {
		return 0, fmt.Errorf("importe manual inválido %q: usa céntimos explícitos", texto)
	}
	return strconv.ParseInt(strings.ReplaceAll(texto, ".", ""), 10, 64)
}

func cifrasPreparacionIVA(v vistaPreparacionIVA) map[string]string {
	var d struct {
		Casillas map[string]struct {
			Centimos int64
			Presente bool
		}
	}
	if json.Unmarshal(v.Declaracion, &d) != nil {
		return nil
	}
	resultado := map[string]string{}
	for codigo, importe := range d.Casillas {
		if !importe.Presente {
			continue
		}
		n := big.NewInt(importe.Centimos)
		signo := ""
		if n.Sign() < 0 {
			signo = "-"
			n.Abs(n)
		}
		euros, centimos := new(big.Int).QuoRem(n, big.NewInt(100), new(big.Int))
		resultado[codigo] = fmt.Sprintf("%s%s.%02d", signo, euros.String(), centimos.Int64())
	}
	return resultado
}

func huellaDocumentoIVA(v vistaPreparacionIVA) (string, error) {
	b, err := json.Marshal(struct {
		Modelo      string
		Ejercicio   int
		Periodo     string
		Datos       datosPreparacionIVA
		Declaracion json.RawMessage
	}{v.Modelo, v.Ejercicio, v.Periodo, v.Datos, v.Declaracion})
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}

func antecedentesIVA390(root string, ejercicio int, identidad Identidad349) ([]modelo390.Antecedente303, error) {
	if identidad.NIF == "" {
		return nil, nil
	}
	b, err := os.ReadFile(filepath.Join(root, "datos", "ejercicios", strconv.Itoa(ejercicio), "iva.json"))
	if err != nil {
		return nil, err
	}
	var year declaraciones.Year
	if err := json.Unmarshal(b, &year); err != nil {
		return nil, err
	}
	antecedentes := append([]modelo390.Antecedente303(nil), year.Anual.Antecedentes303...)
	for i := range antecedentes {
		a := &antecedentes[i]
		clave := expedientes.ClaveDeclaracion{NIF: identidad.NIF, Modelo: "303", Ejercicio: ejercicio, Periodo: a.Periodo}
		detalle, err := archivo.Leer(root, clave, nil)
		if err != nil {
			return nil, err
		}
		for _, version := range detalle.Versiones {
			if version.Version.ID != detalle.VigenteID || !version.Estado.Efectiva {
				continue
			}
			switch version.Estado.Pago.Estado {
			case "pagado":
				texto := version.Estado.Pago.Importe
				if !strings.Contains(texto, ".") {
					texto += ".00"
				} else if len(strings.Split(texto, ".")[1]) == 1 {
					texto += "0"
				}
				importe, err := centimosManualIVA(texto)
				if err != nil {
					return nil, fmt.Errorf("pago 303 %s: %w", a.Periodo, err)
				}
				a.Ingresado = modelo390.Importe{Centimos: modelo390.Centimos(importe), Presente: true}
			case "no_procede":
				a.Ingresado = modelo390.Importe{Presente: true}
			}
		}
	}
	return antecedentes, nil
}

func prepararIVA(modelo string, ejercicio int, periodo string, identidad Identidad349, sim modelos.Simulacion, datos datosPreparacionIVA, huella string, antecedentes []modelo390.Antecedente303) vistaPreparacionIVA {
	v := vistaPreparacionIVA{Modelo: modelo, Ejercicio: ejercicio, Periodo: periodo, Huella: huella, Datos: datos, Simulacion: sim, Errores: []string{}, Avisos: []string{}}
	v.Motor = "modelo" + modelo + "/" + strconv.Itoa(ejercicio)
	if !ejercicioAcreditadoIVA(modelo, ejercicio) {
		v.Errores = append(v.Errores, "El paquete fiscal no acredita este ejercicio; la versión puede guardarse sin exportación")
		return v
	}
	if sim.Incompleta {
		v.Errores = append(v.Errores, "El cálculo del libro es incompleto para exportar el modelo")
	}
	if !datos.RegimenGeneralRevisado || strings.TrimSpace(datos.Fuente) == "" {
		v.Errores = append(v.Errores, "Confirma el régimen general y documenta su fuente")
	}
	if datos.ActividadTipo == "" || datos.ActividadEpigrafe == "" || datos.ActividadDescripcion == "" || datos.FechaAlta == "" {
		v.Errores = append(v.Errores, "Completa la actividad principal y su fecha de alta")
	}
	fechaAlta, fechaErr := time.Parse(time.DateOnly, datos.FechaAlta)
	if datos.FechaAlta != "" && fechaErr != nil {
		v.Errores = append(v.Errores, "La fecha de alta debe ser AAAA-MM-DD")
	}
	fechaPerfil := ""
	if fechaErr == nil {
		fechaPerfil = fechaAlta.Format("02/01/2006")
	}
	if datos.CodigoPostal == "" {
		v.Errores = append(v.Errores, "Completa el código postal del declarante")
	}
	if datos.Resultado != "compensar" && datos.Resultado != "devolver" {
		v.Errores = append(v.Errores, "Elige cómo tratar el resultado si sale negativo: compensar o devolver")
	}
	if identidad.NIF == "" || identidad.Nombre == "" {
		v.Errores = append(v.Errores, "Falta la identidad del obligado activo")
	}
	iban := strings.ToUpper(strings.Join(strings.Fields(datos.IBAN), ""))
	if iban != "" {
		if err := modelo303.ValidarIBAN(iban); err != nil {
			v.Errores = append(v.Errores, "La cuenta IBAN no es válida")
		}
	}
	if modelo == "303" {
		d, err := modelos.Declaracion303DesdeSimulacion(sim, ejercicio, periodo)
		if err != nil {
			v.Errores = append(v.Errores, err.Error())
			return v
		}
		d.Declarante = modelo303.Declarante{NIF: identidad.NIF, Nombre: identidad.Nombre, CodigoPostal: datos.CodigoPostal, Telefono: datos.Telefono, Correo: datos.Correo}
		d.Actividad = modelo303.Actividad{Tipo: datos.ActividadTipo, Epigrafe: datos.ActividadEpigrafe, Descripcion: datos.ActividadDescripcion}
		d.Pago.IBAN = iban
		d.ADevolver = datos.Resultado == "devolver"
		if d.Manuales == nil {
			d.Manuales = map[string]modelo303.Procedencia{}
		}
		for _, m := range datos.Manuales {
			valor, e := centimosManualIVA(m.Importe)
			if e != nil {
				v.Errores = append(v.Errores, e.Error())
				continue
			}
			if _, repetida := d.Manuales[m.Casilla]; repetida {
				v.Errores = append(v.Errores, "Casilla manual duplicada: "+m.Casilla)
				continue
			}
			d.Manuales[m.Casilla] = modelo303.Procedencia{Referencia: m.Referencia, Motivo: m.Motivo}
			d.Casillas[m.Casilla] = modelo303.Importe{Centimos: modelo303.Centimos(valor), Presente: true}
		}
		d, err = modelo303.Preparar(d)
		if err != nil {
			v.Errores = append(v.Errores, err.Error())
			return v
		}
		for _, e := range modelo303.Validar(d) {
			v.Errores = append(v.Errores, e.Mensaje)
		}
		perfil := modelo303.PerfilFiscalDeclarante{MarcaUsoFamiliaIVA: true, General: datos.RegimenGeneralRevisado, VivoEnBizkaia: true, Actividades: []modelo303.ActividadFiscal{{Ejercicio: ejercicio, Principal: true, Epigrafe: datos.ActividadEpigrafe, FechaAlta: fechaPerfil}}}
		fiscal := modelo303.EvaluarFiscal(d, modelo303.ContextoValidacionFiscal{Perfil: &perfil, TieneCuentaDevolucion: strings.TrimSpace(datos.IBAN) != ""})
		for _, e := range fiscal.Errores {
			v.Errores = append(v.Errores, e.Mensaje)
		}
		for _, a := range fiscal.Avisos {
			v.Avisos = append(v.Avisos, a.Mensaje)
		}
		v.Declaracion, err = json.Marshal(d)
		if err != nil {
			v.Errores = append(v.Errores, err.Error())
		}
	} else {
		d, err := modelos.Declaracion390DesdeSimulacion(sim, ejercicio)
		if err != nil {
			v.Errores = append(v.Errores, err.Error())
			return v
		}
		d.Declarante = modelo390.Declarante{NIF: identidad.NIF, Nombre: identidad.Nombre, CodigoPostal: datos.CodigoPostal, Telefono: datos.Telefono, Correo: datos.Correo}
		d.Actividad = modelo390.Actividad{Tipo: datos.ActividadTipo, Epigrafe: datos.ActividadEpigrafe, Descripcion: datos.ActividadDescripcion}
		d.Pago.IBAN = iban
		d.ADevolver = datos.Resultado == "devolver"
		d.SinExistencias = datos.SinExistencias
		d.Antecedentes = append([]modelo390.Antecedente303(nil), antecedentes...)
		if d.Manuales == nil {
			d.Manuales = map[string]modelo390.Procedencia{}
		}
		for _, m := range datos.Manuales {
			valor, e := centimosManualIVA(m.Importe)
			if e != nil {
				v.Errores = append(v.Errores, e.Error())
				continue
			}
			if _, repetida := d.Manuales[m.Casilla]; repetida {
				v.Errores = append(v.Errores, "Casilla manual duplicada: "+m.Casilla)
				continue
			}
			if datos.SinExistencias && (m.Casilla == "140" || m.Casilla == "141") {
				v.Errores = append(v.Errores, "Has marcado que no hay existencias y a la vez ajustas la casilla "+m.Casilla+"; quita uno de los dos")
				continue
			}
			d.Manuales[m.Casilla] = modelo390.Procedencia{Referencia: m.Referencia, Motivo: m.Motivo}
			d.Casillas[m.Casilla] = modelo390.Importe{Centimos: modelo390.Centimos(valor), Presente: true}
		}
		if _, ok := d.Manuales["99"]; !ok {
			resumen, err := modelo390.ResumirAntecedentes(ejercicio, d.Antecedentes)
			if err != nil {
				v.Errores = append(v.Errores, err.Error())
			} else if resumen.Ingresado.Presente {
				d.Casillas["99"] = resumen.Ingresado
				d.Manuales["99"] = modelo390.Procedencia{Referencia: "expediente 303", Motivo: "Pagos acreditados en las versiones vigentes"}
			} else {
				v.Errores = append(v.Errores, "Acredita los ingresos de los 303 o revisa manualmente la casilla 99 con fuente")
			}
		}
		if _, ok := d.Manuales["100"]; !ok {
			v.Errores = append(v.Errores, "Acredita las devoluciones de los 303 o revisa manualmente la casilla 100 con fuente")
		}
		d, err = modelo390.Preparar(d)
		if err != nil {
			v.Errores = append(v.Errores, err.Error())
			return v
		}
		for _, e := range modelo390.Validar(d) {
			v.Errores = append(v.Errores, e.Mensaje)
		}
		perfil := modelo390.PerfilFiscalDeclarante{MarcaUsoFamiliaIVA: true, General: datos.RegimenGeneralRevisado, VivoEnBizkaia: true, Actividades: []modelo390.ActividadFiscal{{Ejercicio: ejercicio, Principal: true, Epigrafe: datos.ActividadEpigrafe, FechaAlta: fechaPerfil}}}
		fiscal := modelo390.EvaluarFiscal(d, modelo390.ContextoValidacionFiscal{Perfil: &perfil, TieneCuentaDevolucion: strings.TrimSpace(datos.IBAN) != ""})
		for _, e := range fiscal.Errores {
			v.Errores = append(v.Errores, e.Mensaje)
		}
		for _, a := range fiscal.Avisos {
			v.Avisos = append(v.Avisos, a.Mensaje)
		}
		v.Declaracion, err = json.Marshal(d)
		if err != nil {
			v.Errores = append(v.Errores, err.Error())
		}
	}
	v.Exportable = len(v.Errores) == 0
	return v
}

func servePreparacionIVA(w http.ResponseWriter, r *http.Request, root string, identidad Identidad349) {
	w.Header().Set("Cache-Control", "no-store")
	if r.Method != http.MethodGet && r.Method != http.MethodPost {
		reply(w, 405, "Método no admitido")
		return
	}
	var p peticionPreparacionIVA
	if r.Method == http.MethodGet {
		p.Modelo = r.URL.Query().Get("modelo")
		p.Ejercicio, _ = strconv.Atoi(r.URL.Query().Get("ejercicio"))
		p.Periodo = r.URL.Query().Get("periodo")
	} else {
		if !fromPanel(r) {
			reply(w, 403, "Solo el panel puede modificar la preparación")
			return
		}
		dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128<<10))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&p); err != nil {
			reply(w, 400, "Preparación IVA inválida")
			return
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			reply(w, 400, "Se admite una sola preparación")
			return
		}
		if !importing.TryLock() {
			reply(w, 409, "Hay otra operación en curso")
			return
		}
		defer importing.Unlock()
	}
	clave, err := clavePreparacionIVA(p.Modelo, p.Ejercicio, p.Periodo)
	if err != nil {
		reply(w, 400, err.Error())
		return
	}
	sim, err := calculoBorrador(root, borradoriva.Periodo{Modelo: p.Modelo, Ejercicio: strconv.Itoa(p.Ejercicio), Periodo: p.Periodo})
	if err != nil {
		reply(w, 409, err.Error())
		return
	}
	var antecedentes []modelo390.Antecedente303
	if p.Modelo == "390" && ejercicioAcreditadoIVA(p.Modelo, p.Ejercicio) {
		antecedentes, err = antecedentesIVA390(root, p.Ejercicio, identidad)
		if err != nil {
			reply(w, 500, err.Error())
			return
		}
	}
	estado, huella, err := leerPreparacionesIVA(root)
	if err != nil {
		reply(w, 500, err.Error())
		return
	}
	if r.Method == http.MethodPost {
		if p.Huella == "" || p.Huella != huella {
			reply(w, 409, "La preparación IVA cambió; recarga antes de guardar")
			return
		}
		if len(p.Datos.Fuente) > 2000 || len(p.Datos.Manuales) > 100 {
			reply(w, 400, "Fuente o casillas manuales fuera de límite")
			return
		}
		estado.Periodos[clave] = p.Datos
		if err := guardarPreparacionesIVA(root, estado); err != nil {
			reply(w, 500, err.Error())
			return
		}
		estado, huella, err = leerPreparacionesIVA(root)
		if err != nil {
			reply(w, 500, err.Error())
			return
		}
	}
	v := prepararIVA(p.Modelo, p.Ejercicio, p.Periodo, identidad, sim, estado.Periodos[clave], huella, antecedentes)
	writeJSON(w, 200, v)
}
