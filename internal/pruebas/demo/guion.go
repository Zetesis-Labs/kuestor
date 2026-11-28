package demo

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"time"
)

type guion struct {
	e *Entorno
	c *Cliente
}

func comprobar(paso string, r Respuesta, err error) (Respuesta, error) {
	if err != nil {
		return r, fmt.Errorf("%s: %w", paso, err)
	}
	if r.Estado != 200 {
		return r, fmt.Errorf("%s: %s", paso, r)
	}
	return r, nil
}

func (g *guion) get(paso, ruta string) (Respuesta, error) {
	r, err := g.c.Get(ruta)
	return comprobar(paso, r, err)
}

func (g *guion) post(paso, ruta string, cuerpo any) (Respuesta, error) {
	r, err := g.c.PostJSON(ruta, cuerpo)
	return comprobar(paso, r, err)
}

func (g *guion) leer(paso, ruta string, destino any) error {
	r, err := g.get(paso, ruta)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(r.Cuerpo, destino); err != nil {
		return fmt.Errorf("%s: %w", paso, err)
	}
	return nil
}

func (e *Entorno) guion() error {
	c, err := e.Titular()
	if err != nil {
		return err
	}
	g := &guion{e: e, c: c}
	return g.todo()
}

func (g *guion) todo() error {
	pasos := []func() error{g.certificado, g.reglas, g.libro, g.sincronizar, g.configuracion, g.vida, g.modelo349, g.declaraciones, g.borradores, g.cierres}
	for _, paso := range pasos {
		if err := paso(); err != nil {
			return err
		}
	}
	return nil
}

func (g *guion) libro() error {
	return sembrarLibro(g.e.simulador.Real(), Obligada, g.e.hoy)
}

func (g *guion) sincronizar() error {
	hoy := g.e.reloj.hoy()
	g.e.reloj.fijar(time.Date(2025, 12, 31, 10, 0, 0, 0, hoy.Location()))
	if _, err := g.post("primera sincronización", "/archivo/lroe/sincronizar", map[string]string{}); err != nil {
		return err
	}
	g.e.reloj.fijar(hoy)
	_, err := g.post("sincronización", "/archivo/lroe/sincronizar", map[string]string{})
	return err
}

func (g *guion) configuracion() error {
	var actual struct {
		Huella      string          `json:"huella"`
		Perfil      json.RawMessage `json:"perfil"`
		Calendarios json.RawMessage `json:"calendarios"`
	}
	if err := g.leer("configuración fiscal", "/archivo/configuracion-fiscal", &actual); err != nil {
		return err
	}
	if len(actual.Calendarios) == 0 || string(actual.Calendarios) == "null" {
		actual.Calendarios = json.RawMessage("[]")
	}
	obligacion := func(modelo, nombre, periodicidad, primero string) map[string]string {
		return map[string]string{"modelo": modelo, "nombre": nombre, "periodicidad": periodicidad, "primer_periodo": primero, "fuente": "Instancia de demostración"}
	}
	base := []map[string]string{obligacion("303", "IVA trimestral", "trimestral", "2026-1T"), obligacion("390", "Resumen anual de IVA", "anual", "2026")}
	intentos := [][]map[string]string{append(slices.Clone(base), obligacion("349", "Operaciones intracomunitarias", "trimestral", "2025-1T")), base}
	var ultimo error
	for _, obligaciones := range intentos {
		r, err := g.c.PostJSON("/archivo/configuracion-fiscal", map[string]any{"huella": actual.Huella, "perfil": actual.Perfil, "calendarios": actual.Calendarios,
			"obligaciones": obligaciones, "motivo": "Alta de la instancia de demostración"})
		if _, ultimo = comprobar("guardar configuración fiscal", r, err); ultimo == nil {
			return nil
		}
	}
	return ultimo
}

func (g *guion) certificado() error {
	p12, err := certificadoDe(Obligada, contrasenaCert, g.e.hoy)
	if err != nil {
		return err
	}
	r, err := g.c.Subir("/archivo/lroe/certificado", "archivo", "certificado.p12", p12, map[string]string{"contrasena": contrasenaCert})
	if _, err = comprobar("certificado", r, err); err != nil {
		return err
	}
	_, err = g.post("contraseña del certificado", "/archivo/lroe/contrasena", map[string]string{"contrasena": contrasenaCert})
	return err
}

func (g *guion) reglas() error {
	regla := func(id, descripcion, importe, desde, hasta string) map[string]string {
		return map[string]string{"id": id, "descripcion": descripcion, "subcapitulo": "2.2", "epigrafe": actividad, "concepto": "64201", "importe": importe,
			"periodicidad": "mensual", "dia": "ultimo", "primer_mes": desde, "ultimo_mes": hasta}
	}
	archivo := map[string]any{"version": 1, "reglas": []map[string]string{
		regla("cuota-autonomos-2025", "Cuota de autónomos de 2025", "350.20", "2025-01", "2025-12"),
		regla("cuota-autonomos-2026", "Cuota de autónomos de 2026", "367.10", "2026-01", "")}}
	return g.subir("reglas recurrentes", "asistencia/recurrentes.json", jsonDe(archivo))
}

func (g *guion) subir(paso, destino string, contenido []byte) error {
	r, err := g.c.Subir("/ficheros/subir", "fichero", destino, contenido, map[string]string{"destino": destino})
	_, err = comprobar(paso, r, err)
	return err
}

func huellaDe(contenido []byte) string {
	suma := sha256.Sum256(contenido)
	return hex.EncodeToString(suma[:])
}

func (g *guion) cierres() error {
	var lista struct {
		Expedientes []struct {
			Modelo    string `json:"modelo"`
			Ejercicio int    `json:"ejercicio"`
			Periodo   string `json:"periodo"`
			Estado    string `json:"estado"`
		} `json:"expedientes"`
	}
	if err := g.leer("expedientes", "/archivo/expedientes", &lista); err != nil {
		return err
	}
	type clave struct {
		Modelo    string `json:"modelo"`
		Ejercicio int    `json:"ejercicio"`
		Periodo   string `json:"periodo"`
	}
	var vencidos []clave
	for _, e := range lista.Expedientes {
		if e.Estado == "vencido" {
			vencidos = append(vencidos, clave{e.Modelo, e.Ejercicio, e.Periodo})
		}
	}
	if _, err := g.post("cierre de expedientes vencidos", "/archivo/expedientes/decidir-bloque", map[string]any{"expedientes": vencidos, "estado": "cerrado", "nota": "Presentada en plazo en la sede electrónica."}); err != nil {
		return err
	}
	var cola struct {
		Elementos []struct {
			Objeto string `json:"objeto"`
			Clave  string `json:"clave"`
			Fecha  string `json:"fecha"`
		} `json:"elementos"`
	}
	if err := g.leer("cola", "/archivo/cola", &cola); err != nil {
		return err
	}
	var sinPDF []map[string]string
	for _, el := range cola.Elementos {
		if el.Objeto == "justificante" {
			sinPDF = append(sinPDF, map[string]string{"objeto": el.Objeto, "clave": el.Clave, "fecha": el.Fecha})
		}
	}
	sort.SliceStable(sinPDF, func(i, j int) bool { return sinPDF[i]["fecha"] < sinPDF[j]["fecha"] })
	if len(sinPDF) > sinTratar {
		tratar := sinPDF[:len(sinPDF)-sinTratar]
		for _, t := range tratar {
			delete(t, "fecha")
		}
		_, err := g.post("tratamiento en bloque de justificantes", "/archivo/tratar-bloque", map[string]any{"elementos": tratar, "estado": "aceptada", "nota": "Factura en papel, guardada en el archivador."})
		return err
	}
	return nil
}

const sinTratar = 6
