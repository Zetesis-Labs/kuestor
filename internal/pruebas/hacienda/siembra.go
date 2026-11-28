package hacienda

import (
	"errors"
	"fmt"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// Contraparte es el destinatario de una factura emitida: un NIF español o un identificador de otro país con su tipo.
type Contraparte struct {
	NIF    string
	Pais   string
	TipoID string
	ID     string
	Nombre string
}

// Emitida es una factura emitida del 1.1 con la estructura TicketBAI que lee el producto. Los importes llevan punto y
// dos decimales. Con CausaNoSujecion se anota como prestación de servicios no sujeta, sin IVA.
type Emitida struct {
	Serie, Numero   string
	Fecha           string
	Hora            string
	Destinatario    Contraparte
	Descripcion     string
	Clave           string
	Epigrafe        string
	Base            string
	TipoIVA         string
	Cuota           string
	Retencion       string
	ImporteTotal    string
	CausaNoSujecion string
}

func diaServicio(iso string) string {
	if len(iso) != 10 {
		return iso
	}
	return iso[8:10] + "-" + iso[5:7] + "-" + iso[0:4]
}

// SembrarEmitida carga una factura emitida del 1.1 en el libro del ejercicio, sin pasar por una presentación.
func (m *Mundo) SembrarEmitida(o lroe.Obligado, ejercicio string, e Emitida) error {
	if e.Numero == "" || len(e.Fecha) != 10 || e.Base == "" || e.Epigrafe == "" {
		return errors.New("factura emitida sin número, fecha, base o epígrafe")
	}
	destino := e.Destinatario
	var quien *nodo
	if destino.Pais != "" {
		quien = rama("IDDestinatario", rama("IDOtro", hoja("CodigoPais", destino.Pais), hoja("IDType", destino.TipoID), hoja("ID", destino.ID)),
			hoja("ApellidosNombreRazonSocial", destino.Nombre))
	} else {
		quien = rama("IDDestinatario", hoja("NIF", destino.NIF), hoja("ApellidosNombreRazonSocial", destino.Nombre))
	}
	var desglose *nodo
	if e.CausaNoSujecion != "" {
		desglose = rama("TipoDesglose", rama("DesgloseTipoOperacion", rama("PrestacionServicios",
			rama("NoSujeta", rama("DetalleNoSujeta", hoja("CausaNoSujecion", e.CausaNoSujecion), hoja("Importe", e.Base))))))
	} else {
		desglose = rama("TipoDesglose", rama("DesgloseFactura", rama("Sujeta", rama("NoExenta", rama("DetalleNoExenta", hoja("TipoNoExenta", "S1"),
			rama("DesgloseIVA", rama("DetalleIVA", hoja("BaseImponible", e.Base), hoja("TipoImpositivo", e.TipoIVA), hoja("CuotaImpuesto", e.Cuota))))))))
	}
	total := e.ImporteTotal
	if total == "" {
		total = e.Base
	}
	factura := rama("Factura",
		rama("CabeceraFactura", hojaOpcional("SerieFactura", e.Serie), hoja("NumFactura", e.Numero), hoja("FechaExpedicionFactura", diaServicio(e.Fecha)), hojaOpcional("HoraExpedicionFactura", e.Hora)),
		rama("DatosFactura", hoja("DescripcionFactura", e.Descripcion), hoja("ImporteTotalFactura", total), hojaOpcional("RetencionSoportada", e.Retencion),
			rama("Claves", rama("IDClave", hoja("ClaveRegimenIvaOpTrascendencia", e.Clave)))),
		desglose)
	ticket := rama("TicketBai", rama("Cabecera", hoja("IDVersionTBAI", "1.2")),
		rama("Sujetos", rama("Emisor", hoja("NIF", o.NIF), hoja("ApellidosNombreRazonSocial", o.NombreCompleto())), rama("Destinatarios", quien)), factura)
	renta := rama("Renta", rama("DetalleRenta", hoja("Epigrafe", e.Epigrafe), hoja("ImporteIngresoIRPF", e.Base)))
	m.sim.mu.Lock()
	defer m.sim.mu.Unlock()
	l := m.libro(o.NIF, lroe.IngresosConSG.Codigo, ejercicio)
	l.registros = append(l.registros, &registro{clave: e.Serie + "|" + e.Numero + "|" + e.Fecha, contenido: []*nodo{ticket, renta}, estado: "Correcto"})
	return nil
}

func (m *Mundo) sembrar(peticion []byte, err error) error {
	if err != nil {
		return err
	}
	m.sim.mu.Lock()
	defer m.sim.mu.Unlock()
	respuesta, err := m.aplicar(peticion)
	if err != nil {
		return err
	}
	if respuesta.Tipo != "Correcto" {
		return fmt.Errorf("la siembra no se aceptó: %s", respuesta.Tipo)
	}
	return nil
}

// SembrarPeticion carga en el libro lo que dice una petición de alta ya formada, que tiene que aceptarse entera. Sirve
// para sembrar datos que el producto no prepararía, como los de una exportación antigua.
func (m *Mundo) SembrarPeticion(peticion []byte) error { return m.sembrar(peticion, nil) }

// SembrarRecibida carga una factura recibida del 2.1 con la misma petición que el producto prepararía para darla de alta.
func (m *Mundo) SembrarRecibida(o lroe.Obligado, ejercicio string, f lroe.FacturaRecibida) error {
	peticion, _, err := lroe.EscribirAltaGastos(o, ejercicio, []lroe.FacturaRecibida{f})
	return m.sembrar(peticion, err)
}

// SembrarGastoSinFactura carga un gasto sin factura del 2.2.
func (m *Mundo) SembrarGastoSinFactura(o lroe.Obligado, ejercicio string, g lroe.GastoSinFactura) error {
	peticion, err := lroe.EscribirGastosSinFactura(o, ejercicio, lroe.Alta, []lroe.GastoSinFactura{g})
	return m.sembrar(peticion, err)
}

// SembrarBien carga el alta de un bien del 3.1.
func (m *Mundo) SembrarBien(o lroe.Obligado, ejercicio string, b lroe.AltaBien) error {
	peticion, err := lroe.EscribirAltaBienes(o, ejercicio, []lroe.AltaBien{b})
	return m.sembrar(peticion, err)
}
