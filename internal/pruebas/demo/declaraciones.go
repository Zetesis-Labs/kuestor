package demo

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/borradoriva"
)

const fuenteCensal = "Alta censal inventada para la demostración"

type periodoIVA struct {
	modelo, periodo string
	ejercicio       int
}

func (p periodoIVA) consulta() string {
	return fmt.Sprintf("modelo=%s&ejercicio=%d&periodo=%s", p.modelo, p.ejercicio, p.periodo)
}

func (g *guion) enFecha(momento time.Time, accion func() error) error {
	hoy := g.e.reloj.hoy()
	g.e.reloj.fijar(momento)
	err := accion()
	g.e.reloj.fijar(hoy)
	return err
}

func madrid(g *guion, dia string, hora int) time.Time {
	t, err := time.ParseInLocation(time.DateOnly, dia, g.e.hoy.Location())
	if err != nil {
		panic(err)
	}
	return t.Add(time.Duration(hora) * time.Hour)
}

func (g *guion) modelo349() error {
	periodo := map[string]any{"ejercicio": 2026, "codigo": "10", "trimestral_acreditado": false, "bimestre_truncado": false, "declaracion_no_presentada": true}
	ruta := "/archivo/modelos/349?ejercicio=2026&periodo=10"
	type vista struct {
		HuellaLibro    string `json:"huella_libro"`
		HuellaRevision string `json:"huella_revision"`
		Borrador       struct {
			Candidatos []struct {
				RegistroID string `json:"registro_id"`
				Numero     string `json:"numero"`
				Fecha      string `json:"fecha"`
				NIFIVA     string `json:"nif_iva"`
				Pais       string `json:"pais"`
			} `json:"candidatos"`
		} `json:"borrador"`
	}
	var v vista
	if err := g.leer("349 de octubre", ruta, &v); err != nil {
		return err
	}
	clasificaciones := map[string]any{}
	enOctubre := 0
	for _, c := range v.Borrador.Candidatos {
		if c.NIFIVA != beispiel.id {
			continue
		}
		ejercicio, _ := strconv.Atoi(c.Fecha[:4])
		if c.Fecha[:7] == "2026-10" {
			enOctubre++
		}
		devengo, fuente := c.Fecha[5:7], "Factura "+c.Numero+" y contrato de servicios inventados"
		if c.Fecha[:7] == "2026-10" {
			devengo, fuente = "09", "Servicios terminados el 30/09/2026 según el acta inventada; la factura "+c.Numero+" se emitió el 10/10"
		}
		clasificaciones[c.RegistroID] = map[string]any{"clave_operacion": "S", "pais": c.Pais, "nif_iva": c.NIFIVA,
			"periodo_devengo": map[string]any{"ejercicio": ejercicio, "codigo": devengo}, "fuente_devengo": fuente}
	}
	if enOctubre != 1 {
		return fmt.Errorf("349 de octubre: se esperaba una operación de octubre y hay %d", enOctubre)
	}
	if _, err := g.post("guardar 349 de octubre", "/archivo/modelos/349", map[string]any{"periodo": periodo, "huella_libro": v.HuellaLibro, "huella_revision": v.HuellaRevision,
		"declarante": map[string]string{"telefono": "944000000", "contacto": "ANE ETXEBARRIA"}, "clasificaciones": clasificaciones,
		"datos_modelo": map[string]any{"sustitutiva": false, "referencia_anterior": "", "motivo": "", "operaciones": []map[string]any{{"id": "servicios-beispiel-octubre", "fuente": "Contrato marco inventado: servicios de octubre, pendientes de facturar en noviembre",
			"datos": map[string]any{"clave_operacion": "S", "operador": map[string]string{"pais": "DE", "nif_iva": beispiel.id, "nombre": beispiel.nombre}, "base_centimos": 180000}}}, "rectificaciones": []any{}},
		"revision_roi": map[string]string{"estado": "inscrito", "comprobado_el": g.e.hoy.AddDate(0, 0, -3).Format(time.DateOnly), "fuente": "Consulta censal inventada para la demostración"}}); err != nil {
		return err
	}
	for _, consulta := range []map[string]any{{"destino": "declarante"}, {"destino": "operador", "pais": "DE", "nif_iva": beispiel.id}} {
		if err := g.leer("349 de octubre", ruta, &v); err != nil {
			return err
		}
		consulta["periodo"], consulta["huella_libro"], consulta["huella_revision"] = periodo, v.HuellaLibro, v.HuellaRevision
		if _, err := g.post("VIES del 349 de octubre", "/archivo/modelos/349/vies", consulta); err != nil {
			return err
		}
	}
	return nil
}

func (g *guion) guardarDatosIVA(p periodoIVA) error {
	var v struct {
		Huella string `json:"huella"`
	}
	if err := g.leer("preparación "+p.modelo+" "+p.periodo, "/archivo/modelos/iva?"+p.consulta(), &v); err != nil {
		return err
	}
	datos := map[string]any{"codigo_postal": "48001", "telefono": "944000000", "correo": CorreoTitular, "actividad_tipo": "1", "actividad_epigrafe": "1",
		"actividad_descripcion": "SERVICIOS PROFESIONALES", "fecha_alta": "2024-01-01", "regimen_general_revisado": true, "fuente": fuenteCensal, "resultado": "compensar"}
	_, err := g.post("datos del "+p.modelo+" "+p.periodo, "/archivo/modelos/iva", map[string]any{"modelo": p.modelo, "ejercicio": p.ejercicio, "periodo": p.periodo, "huella": v.Huella, "datos": datos})
	return err
}

type detalleDeclaracion struct {
	HuellaActual string `json:"huella_actual"`
	Actual       struct {
		Cifras map[string]string `json:"cifras"`
	} `json:"actual"`
	Versiones []struct {
		Version struct {
			ID string `json:"id"`
		} `json:"version"`
		Estado struct {
			Estado string `json:"estado"`
		} `json:"estado"`
		Documentos []struct {
			ID     string `json:"id"`
			Nombre string `json:"nombre"`
		} `json:"documentos"`
	} `json:"versiones"`
}

func (g *guion) detalle(p periodoIVA) (detalleDeclaracion, error) {
	var d detalleDeclaracion
	err := g.leer("detalle del "+p.modelo+" "+p.periodo, "/archivo/expedientes/detalle?"+p.consulta(), &d)
	return d, err
}

func (g *guion) prepararVersion(p periodoIVA) (string, detalleDeclaracion, error) {
	d, err := g.detalle(p)
	if err != nil {
		return "", d, err
	}
	if _, err = g.post("versión preparada del "+p.modelo+" "+p.periodo, "/archivo/expedientes/preparar", map[string]any{"modelo": p.modelo, "ejercicio": p.ejercicio, "periodo": p.periodo, "huella_actual": d.HuellaActual}); err != nil {
		return "", d, err
	}
	actualizado, err := g.detalle(p)
	if err != nil || len(actualizado.Versiones) == 0 {
		return "", actualizado, fmt.Errorf("versión preparada del %s %s: no consta (%v)", p.modelo, p.periodo, err)
	}
	return actualizado.Versiones[len(actualizado.Versiones)-1].Version.ID, actualizado, nil
}

func sumarCentimos(importe string, centimos int64) string {
	negativo := strings.HasPrefix(importe, "-")
	n, err := strconv.ParseInt(strings.NewReplacer(".", "", "-", "").Replace(importe), 10, 64)
	if err != nil {
		panic(err)
	}
	if negativo {
		n = -n
	}
	n += centimos
	signo := ""
	if n < 0 {
		signo, n = "-", -n
	}
	return signo + centimosAEuros(n)
}

func (g *guion) presentar(p periodoIVA, version, registro, presentada string, cifras map[string]string) error {
	pdf := pdfDeDeclaracion(p.modelo, strconv.Itoa(p.ejercicio), p.periodo, Obligada.NIF, registro, presentada, cifras)
	nombreJustificante := "justificante-" + strings.ToLower(p.modelo) + "-" + strings.ToLower(p.periodo) + ".pdf"
	r, err := g.c.Subir("/archivo/expedientes/documento", "fichero", nombreJustificante, pdf,
		map[string]string{"modelo": p.modelo, "ejercicio": strconv.Itoa(p.ejercicio), "periodo": p.periodo, "version_id": version, "clase": "justificante"})
	if _, err = comprobar("justificante del "+p.modelo+" "+p.periodo, r, err); err != nil {
		return err
	}
	d, err := g.detalle(p)
	if err != nil {
		return err
	}
	for _, v := range d.Versiones {
		if v.Version.ID != version {
			continue
		}
		justificante := ""
		for _, doc := range v.Documentos {
			if doc.Nombre == nombreJustificante {
				justificante = doc.ID
			}
		}
		if justificante == "" {
			return fmt.Errorf("presentación del %s %s: falta el justificante en la versión", p.modelo, p.periodo)
		}
		_, err = g.post("presentación del "+p.modelo+" "+p.periodo, "/archivo/expedientes/presentacion", map[string]any{"modelo": p.modelo, "ejercicio": p.ejercicio, "periodo": p.periodo,
			"version_id": version, "declaracion_id": justificante, "justificante_id": justificante, "estado": "verificado"})
		return err
	}
	return fmt.Errorf("presentación del %s %s: la versión no consta", p.modelo, p.periodo)
}

func (g *guion) declaraciones() error {
	trimestres := []periodoIVA{{"303", "1T", 2026}, {"303", "2T", 2026}, {"303", "3T", 2026}, {"390", "ANUAL", 2026}}
	for _, p := range trimestres {
		if err := g.guardarDatosIVA(p); err != nil {
			return err
		}
	}
	primero := periodoIVA{"303", "1T", 2026}
	if err := g.enFecha(madrid(g, "2026-04-20", 10), func() error {
		version, d, err := g.prepararVersion(primero)
		if err != nil {
			return err
		}
		cifra := d.Actual.Cifras["36"]
		if err = g.presentar(primero, version, "G2026040001A", "20/04/2026 10:30:00", d.Actual.Cifras); err != nil {
			return err
		}
		_, err = g.post("pago del 303 1T", "/archivo/expedientes/pago", map[string]any{"modelo": "303", "ejercicio": 2026, "periodo": "1T", "version_id": version,
			"estado": "pagado", "importe": cifra, "fecha": "2026-04-20", "referencia": "NRC inventado 0001"})
		return err
	}); err != nil {
		return err
	}
	segundo := periodoIVA{"303", "2T", 2026}
	if err := g.enFecha(madrid(g, "2026-07-20", 10), func() error {
		version, d, err := g.prepararVersion(segundo)
		if err != nil {
			return err
		}
		distintas := map[string]string{}
		for c, v := range d.Actual.Cifras {
			distintas[c] = v
		}
		distintas["36"] = sumarCentimos(distintas["36"], 100)
		return g.presentar(segundo, version, "G2026070001B", "20/07/2026 10:30:00", distintas)
	}); err != nil {
		return err
	}
	return g.enFecha(madrid(g, "2026-10-20", 10), func() error {
		_, _, err := g.prepararVersion(periodoIVA{"303", "3T", 2026})
		return err
	})
}

func (g *guion) borradores() error {
	var iva struct {
		Trimestres []struct {
			Trimestre string `json:"trimestre"`
			Sim       *struct {
				Casillas []struct{ Casilla, Importe string } `json:"casillas"`
			} `json:"simulacion_303"`
		} `json:"trimestres"`
	}
	if err := g.leer("cálculo del IVA de 2026", "/archivo/datos/ejercicios/2026/iva.json", &iva); err != nil {
		return err
	}
	solicitar := func(trimestre string, dia string, oficial func(map[string]string)) error {
		casillas := map[string]string{}
		for _, q := range iva.Trimestres {
			if q.Trimestre == trimestre && q.Sim != nil {
				for _, c := range q.Sim.Casillas {
					casillas[c.Casilla] = c.Importe
				}
			}
		}
		if len(casillas) == 0 {
			return fmt.Errorf("no hay cálculo del 303 %s para el borrador", trimestre)
		}
		if oficial != nil {
			oficial(casillas)
		}
		p := borradoriva.Periodo{Modelo: "303", Ejercicio: "2026", Periodo: trimestre}
		g.e.bizkaia.preparar(p, casillas)
		return g.enFecha(madrid(g, dia, 10), func() error {
			_, err := g.post("solicitud del borrador del 303 "+trimestre, "/archivo/iva/borrador/solicitar", map[string]string{"modelo": "303", "ejercicio": "2026", "periodo": trimestre, "contrasena": contrasenaCert})
			return err
		})
	}
	if err := solicitar("2T", "2026-07-15", nil); err != nil {
		return err
	}
	if err := solicitar("3T", "2026-10-15", func(c map[string]string) { c["24"] = sumarCentimos(c["24"], 350) }); err != nil {
		return err
	}
	var estado struct {
		IDSolicitud string `json:"id_solicitud"`
	}
	if err := g.leer("borrador del 303 3T", "/archivo/iva/borrador?modelo=303&ejercicio=2026&periodo=3T", &estado); err != nil {
		return err
	}
	return g.enFecha(madrid(g, "2026-10-16", 9), func() error {
		_, err := g.post("recogida del borrador del 303 3T", "/archivo/iva/borrador/recoger", map[string]string{"modelo": "303", "ejercicio": "2026", "periodo": "3T", "id_solicitud": estado.IDSolicitud, "contrasena": contrasenaCert})
		return err
	})
}
