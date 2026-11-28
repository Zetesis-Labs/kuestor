package demo

import (
	"encoding/json"
	"fmt"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

type preparado struct {
	Carpeta string `json:"carpeta"`
}

type preparacion struct {
	Semilla      *preparado  `json:"semilla"`
	Semillas     []preparado `json:"semillas"`
	Expediente   *preparado  `json:"expediente"`
	Modificacion *preparado  `json:"modificacion"`
	Anulacion    *preparado  `json:"anulacion"`
	Carpeta      string      `json:"carpeta"`
}

func (p preparacion) principal() string {
	switch {
	case p.Carpeta != "":
		return p.Carpeta
	case p.Expediente != nil:
		return p.Expediente.Carpeta
	case p.Modificacion != nil:
		return p.Modificacion.Carpeta
	case p.Anulacion != nil:
		return p.Anulacion.Carpeta
	}
	return ""
}

func (p preparacion) semillas() []string {
	var carpetas []string
	for _, s := range p.Semillas {
		carpetas = append(carpetas, s.Carpeta)
	}
	if p.Semilla != nil {
		carpetas = append(carpetas, p.Semilla.Carpeta)
	}
	return carpetas
}

func (g *guion) preparar(paso string, cuerpo map[string]any) (preparacion, error) {
	r, err := g.post(paso, "/archivo/lroe/preparar", cuerpo)
	if err != nil {
		return preparacion{}, err
	}
	var p preparacion
	if err = json.Unmarshal(r.Cuerpo, &p); err != nil {
		return p, fmt.Errorf("%s: %w", paso, err)
	}
	if p.principal() == "" {
		return p, fmt.Errorf("%s: la respuesta no trae expediente: %s", paso, r.Cuerpo)
	}
	return p, nil
}

func (g *guion) enviar(paso, carpeta string, pruebas bool) error {
	_, err := g.post(paso, "/archivo/lroe/enviar", map[string]any{"carpeta": carpeta, "pruebas": pruebas})
	return err
}

func (g *guion) ensayar(paso string, p preparacion) error {
	for _, semilla := range p.semillas() {
		if err := g.enviar(paso+": semilla", semilla, true); err != nil {
			return err
		}
	}
	return g.enviar(paso+": ensayo", p.principal(), true)
}

func (g *guion) ensayarYEnviar(paso string, p preparacion) error {
	if err := g.ensayar(paso, p); err != nil {
		return err
	}
	return g.enviar(paso+": envío real", p.principal(), false)
}

type recibidaNueva struct {
	nombre    string
	proveedor proveedor
	numero    string
	dia       string
	concepto  string
	base      int64
}

func (r recibidaNueva) factura() lroe.FacturaRecibida {
	soportada := cuotaDe(r.base, 21)
	linea := map[string]string{"Epigrafe": actividad, "BienAfectoIRPFYOIVA": "N", "Concepto": r.concepto, "InversionSujetoPasivo": "N", "BaseImponible": centimosAEuros(r.base),
		"TipoImpositivo": "21.00", "CuotaIVASoportada": centimosAEuros(soportada), "CuotaIVADeducible": centimosAEuros(soportada), "ImporteGastoIRPF": centimosAEuros(r.base)}
	return lroe.FacturaRecibida{EmisorNIF: r.proveedor.id, EmisorNombre: r.proveedor.nombre, Numero: r.numero, FechaExpedicion: r.dia, FechaOperacion: r.dia, FechaRecepcion: r.dia,
		TipoFactura: "F1", Descripcion: "Servicio facturado por " + r.proveedor.nombre, Clave: "01", ImporteTotal: centimosAEuros(r.base + soportada), Lineas: []map[string]string{linea}}
}

func (g *guion) recibida(r recibidaNueva) (preparacion, error) {
	ruta := "originales/facturas-recibidas/" + r.nombre + ".pdf"
	pdf := pdfDeFactura(r.proveedor, r.numero, r.dia, r.base)
	if err := g.subir("PDF de "+r.nombre, ruta, pdf); err != nil {
		return preparacion{}, err
	}
	respuesta, err := g.post("preparar "+r.nombre, "/archivo/lroe/recibidas", map[string]any{"accion": "preparar", "ruta": ruta, "sha256": huellaDe(pdf), "revision": "", "ejercicio": r.dia[:4], "factura": r.factura()})
	if err != nil {
		return preparacion{}, err
	}
	var entrada struct {
		Expediente string `json:"expediente"`
	}
	if err = json.Unmarshal(respuesta.Cuerpo, &entrada); err != nil || entrada.Expediente == "" {
		return preparacion{}, fmt.Errorf("preparar %s: sin expediente: %s", r.nombre, respuesta.Cuerpo)
	}
	return preparacion{Carpeta: entrada.Expediente}, nil
}

func (g *guion) vida() error {
	pasos := []func() error{g.recibidas, g.gastoPuntual, g.ajustes, g.anulacion, g.bien}
	for _, paso := range pasos {
		if err := paso(); err != nil {
			return err
		}
	}
	return nil
}

func (g *guion) recibidas() error {
	completa, err := g.recibida(recibidaNueva{"papeleria-noviembre", papeleria, "P-26-0231", "2026-11-04", aprovisionamient, 21450})
	if err != nil {
		return err
	}
	if err = g.ensayarYEnviar("recibida enviada", completa); err != nil {
		return err
	}
	ensayada, err := g.recibida(recibidaNueva{"mantenimiento-noviembre", informatica, "INF-2026-0402", "2026-11-10", otros, 9500})
	if err != nil {
		return err
	}
	if err = g.ensayar("recibida ensayada", ensayada); err != nil {
		return err
	}
	if _, err = g.recibida(recibidaNueva{"gestoria-noviembre", gestoria, "G/26/11", "2026-11-17", servicios, 18000}); err != nil {
		return err
	}
	duplicada := recibidaNueva{"programas-noviembre", programas, "PM-2026-11", "2026-11-12", otros, 2900}
	if err = g.e.simulador.Pruebas().SembrarRecibida(Obligada, "2026", duplicada.factura()); err != nil {
		return err
	}
	rechazada, err := g.recibida(duplicada)
	if err != nil {
		return err
	}
	if err = g.enviar("recibida rechazada en pruebas", rechazada.principal(), true); err != nil {
		return err
	}
	retirada, err := g.recibida(recibidaNueva{"telefono-noviembre", telefonia, "T26110418", "2026-11-05", suministros, 3470})
	if err != nil {
		return err
	}
	_, err = g.post("retirar expediente", "/archivo/lroe/retirar", map[string]any{"carpeta": retirada.principal(), "motivo": "El proveedor rectificó la factura y se espera la nueva."})
	return err
}

func (g *guion) gastoPuntual() error {
	ruta := "originales/gastos-sin-factura/tasa-registro.pdf"
	justificante := pdfDeTexto("RESGUARDO DE PAGO", "Concepto: Tasa de registro pagada en ventanilla", "Fecha: 03/11/2026", "Importe: 48,00 €", "Pagador: "+Obligada.NombreCompleto()+" - NIF "+Obligada.NIF)
	if err := g.subir("justificante del gasto sin factura", ruta, justificante); err != nil {
		return err
	}
	p, err := g.preparar("gasto sin factura", map[string]any{"tipo": "sin_factura", "ejercicio": "2026",
		"gasto":         lroe.GastoSinFactura{FechaOperacion: "2026-11-03", Epigrafe: actividad, Concepto: "631", Importe: "48.00"},
		"descripcion":   "Tasa de registro pagada en ventanilla",
		"justificantes": []map[string]string{{"ruta": ruta, "sha256": huellaDe(justificante)}}})
	if err != nil {
		return err
	}
	return g.ensayarYEnviar("gasto sin factura", p)
}

type facturaAjustable struct {
	Clave   string `json:"clave"`
	Huella  string `json:"huella"`
	Estado  string `json:"estado"`
	Factura struct {
		Numero string `json:"numero"`
	} `json:"factura"`
}

func (g *guion) facturasDelDosUno() (map[string]facturaAjustable, error) {
	var revision struct {
		Facturas []facturaAjustable `json:"facturas"`
	}
	if err := g.leer("ajustes del 2.1", "/archivo/lroe/ajustes/2026", &revision); err != nil {
		return nil, err
	}
	porNumero := map[string]facturaAjustable{}
	for _, f := range revision.Facturas {
		porNumero[f.Factura.Numero] = f
	}
	return porNumero, nil
}

func (g *guion) ajustar(numero, concepto, nota string) error {
	facturas, err := g.facturasDelDosUno()
	if err != nil {
		return err
	}
	f, ok := facturas[numero]
	if !ok {
		return fmt.Errorf("la factura %s no está en el 2.1", numero)
	}
	_, err = g.post("ajuste de "+numero, "/archivo/lroe/ajustes/2026", map[string]any{"clave": f.Clave, "nota": nota,
		"lineas": []map[string]any{{"linea": 1, "campos": map[string]string{"Concepto": concepto}}}})
	return err
}

func (g *guion) ajustes() error {
	if err := g.ajustar("PM-2026-01", servicios, "Reclasificada como servicio profesional."); err != nil {
		return err
	}
	p, err := g.preparar("ajuste aplicado", map[string]any{"tipo": "ajustes", "nombre": "ajuste-programas", "ejercicio": "2026"})
	if err != nil {
		return err
	}
	if err = g.ensayarYEnviar("ajuste aplicado", p); err != nil {
		return err
	}
	for _, numero := range []string{"PM-2026-02", "PM-2026-03", "PM-2026-04"} {
		if err = g.ajustar(numero, servicios, "Reclasificada como servicio profesional."); err != nil {
			return err
		}
	}
	facturas, err := g.facturasDelDosUno()
	if err != nil {
		return err
	}
	var seleccion []map[string]string
	for _, numero := range []string{"PM-2026-02", "PM-2026-03", "PM-2026-04"} {
		seleccion = append(seleccion, map[string]string{"clave": facturas[numero].Clave, "huella": facturas[numero].Huella})
	}
	lote, err := g.preparar("lote de ajustes", map[string]any{"tipo": "lote", "nombre": "lote-programas", "ejercicio": "2026", "operacion_lote": "ajustes_2_1",
		"nota": "Reclasificación de los programas del primer trimestre.", "seleccion": seleccion})
	if err != nil {
		return err
	}
	if err = g.ensayarYEnviar("lote de ajustes", lote); err != nil {
		return err
	}
	return g.ajustar("PM-2026-05", servicios, "Pendiente de confirmar con el proveedor.")
}

func (g *guion) anulacion() error {
	facturas, err := g.facturasDelDosUno()
	if err != nil {
		return err
	}
	f, ok := facturas["PM-2026-09"]
	if !ok {
		return fmt.Errorf("la factura PM-2026-09 no está en el 2.1")
	}
	p, err := g.preparar("anulación de factura recibida", map[string]any{"tipo": "anulacion_2_1", "nombre": "anulacion-programas", "ejercicio": "2026",
		"clave": f.Clave, "huella": f.Huella, "nota": "Factura duplicada por el proveedor."})
	if err != nil {
		return err
	}
	return g.ensayarYEnviar("anulación de factura recibida", p)
}

func (g *guion) bien() error {
	p, err := g.preparar("alta de bien", map[string]any{"tipo": "bien", "nombre": "bien-monitor", "ejercicio": "2026", "subcapitulo": "3.1", "operacion": "A00",
		"nota": "Segundo monitor comprado en octubre.", "campos": map[string]string{"ReferenciaBien": "MONITOR-26", "FechaOperacion": "2026-10-20", "FechaInicioUtilizacion": "2026-10-20",
			"MarcaBienInversionEfectosIVA": "N", "Titulo": "P", "TipoBien": "I", "DatosBien/Otro/DescripcionAdicional": "Segundo monitor", "Epigrafe": actividad,
			"PorcentajeAfectacion": "100.00", "ValorAmortizableInicial": "329.00", "SistemaAmortizacion": "1"}})
	if err != nil {
		return err
	}
	return g.ensayarYEnviar("alta de bien", p)
}
