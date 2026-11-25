package demo

import (
	"fmt"
	"strconv"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"github.com/Zetesis-Labs/kuestor/internal/pruebas/hacienda"
)

const actividad = "276300"

var ejerciciosDelLibro = []int{2025, 2026}

type cliente struct {
	id, nombre, pais string
}

var (
	talleres    = cliente{id: "B00000001", nombre: "TALLERES EJEMPLO SL"}
	estudio     = cliente{id: "B00000002", nombre: "ESTUDIO DEMO SLP"}
	cooperativa = cliente{id: "F00000003", nombre: "COOPERATIVA FICTICIA S.COOP."}
	beispiel    = cliente{id: "DE111111117", nombre: "BEISPIEL GMBH", pais: "DE"}
)

type proveedor struct {
	id, nombre string
}

var (
	gestoria    = proveedor{"B00000011", "GESTORÍA MODELO SL"}
	coworking   = proveedor{"B00000012", "ESPACIO COMPARTIDO SL"}
	telefonia   = proveedor{"A00000013", "TELEFONÍA INVENTADA SA"}
	informatica = proveedor{"B00000014", "INFORMÁTICA DE MUESTRA SL"}
	papeleria   = proveedor{"B00000015", "PAPELERÍA EJEMPLO SL"}
	programas   = proveedor{"B00000016", "PROGRAMAS DE MUESTRA SL"}
)

const (
	servicios        = "623"
	arrendamientos   = "621"
	suministros      = "628"
	otros            = "629"
	aprovisionamient = "602"
)

func centimosAEuros(c int64) string {
	return fmt.Sprintf("%d.%02d", c/100, c%100)
}

func cuotaDe(base, tipo int64) int64 { return (base*tipo + 50) / 100 }

func fechaISO(ejercicio, mes, dia int) string {
	return fmt.Sprintf("%04d-%02d-%02d", ejercicio, mes, dia)
}

func mesesHasta(ejercicio int, hoy time.Time) int {
	if ejercicio < hoy.Year() {
		return 12
	}
	if ejercicio > hoy.Year() {
		return 0
	}
	return int(hoy.Month()) - 1
}

func emitida(ejercicio, mes, dia, numero int, c cliente, base, retencion int64) hacienda.Emitida {
	e := hacienda.Emitida{Serie: fmt.Sprintf("F%d", ejercicio), Numero: fmt.Sprintf("%03d", numero), Fecha: fechaISO(ejercicio, mes, dia),
		Descripcion: "Servicios profesionales", Clave: "01", Epigrafe: actividad, Base: centimosAEuros(base)}
	if c.pais != "" {
		e.Destinatario = hacienda.Contraparte{Pais: c.pais, TipoID: "02", ID: c.id, Nombre: c.nombre}
		e.CausaNoSujecion = "RL"
		e.ImporteTotal = centimosAEuros(base)
		return e
	}
	iva := cuotaDe(base, 21)
	e.Destinatario = hacienda.Contraparte{NIF: c.id, Nombre: c.nombre}
	e.TipoIVA, e.Cuota = "21.00", centimosAEuros(iva)
	e.ImporteTotal = centimosAEuros(base + iva)
	if retenido := cuotaDe(base, retencion); retenido != 0 {
		e.Retencion = centimosAEuros(retenido)
	}
	return e
}

func emitidas(ejercicio, hasta int) []hacienda.Emitida {
	var filas []hacienda.Emitida
	numero := 0
	tarifa := int64(310000)
	if ejercicio == 2025 {
		tarifa = 290000
	}
	for mes := 1; mes <= hasta; mes++ {
		numero++
		filas = append(filas, emitida(ejercicio, mes, 28, numero, cooperativa, tarifa, 15))
		if mes%2 == 0 {
			numero++
			filas = append(filas, emitida(ejercicio, mes, 15, numero, talleres, 84000+int64(mes)*3500, 15))
		}
		if mes%3 == 0 {
			numero++
			filas = append(filas, emitida(ejercicio, mes, 20, numero, estudio, 126000+int64(mes)*1000, 15))
		}
		if (ejercicio == 2025 && (mes == 5 || mes == 11)) || (ejercicio != 2025 && mes == 10) {
			numero++
			filas = append(filas, emitida(ejercicio, mes, 10, numero, beispiel, 180000, 0))
		}
	}
	return filas
}

type opcionesRecibida struct {
	bien      string
	deducible int64
}

func recibida(ejercicio, mes, dia int, numero string, p proveedor, concepto string, base int64, o opcionesRecibida) lroe.FacturaRecibida {
	soportada := cuotaDe(base, 21)
	porcentaje := o.deducible
	if porcentaje == 0 {
		porcentaje = 100
	}
	deducible := cuotaDe(soportada, porcentaje)
	linea := map[string]string{"Epigrafe": actividad, "InversionSujetoPasivo": "N", "BaseImponible": centimosAEuros(base), "TipoImpositivo": "21.00",
		"CuotaIVASoportada": centimosAEuros(soportada), "CuotaIVADeducible": centimosAEuros(deducible)}
	switch {
	case o.bien != "" && concepto == "":
		linea["BienAfectoIRPFYOIVA"], linea["ReferenciaBien"] = "R", o.bien
	case o.bien != "":
		linea["BienAfectoIRPFYOIVA"], linea["Concepto"], linea["ReferenciaBien"], linea["ImporteGastoIRPF"] = "N", concepto, o.bien, centimosAEuros(base)
	default:
		linea["BienAfectoIRPFYOIVA"], linea["Concepto"], linea["ImporteGastoIRPF"] = "N", concepto, centimosAEuros(base)
	}
	fecha := fechaISO(ejercicio, mes, dia)
	return lroe.FacturaRecibida{EmisorNIF: p.id, EmisorNombre: p.nombre, Numero: numero, FechaExpedicion: fecha, FechaOperacion: fecha, FechaRecepcion: fecha,
		TipoFactura: "F1", Descripcion: "Servicio facturado por " + p.nombre, Clave: "01", ImporteTotal: centimosAEuros(base + soportada), Lineas: []map[string]string{linea}}
}

func recibidas(ejercicio, hasta int) []lroe.FacturaRecibida {
	var filas []lroe.FacturaRecibida
	corto := strconv.Itoa(ejercicio)[2:]
	for mes := 1; mes <= hasta; mes++ {
		orden := fmt.Sprintf("%02d", mes)
		filas = append(filas,
			recibida(ejercicio, mes, 1, "C-"+corto+orden, coworking, arrendamientos, 16500, opcionesRecibida{bien: "PUESTO-" + corto}),
			recibida(ejercicio, mes, 5, "T"+corto+orden+"0417", telefonia, suministros, 3470, opcionesRecibida{deducible: 50}),
			recibida(ejercicio, mes, 12, fmt.Sprintf("PM-%d-%s", ejercicio, orden), programas, otros, 2900, opcionesRecibida{}))
		if mes%3 == 0 {
			filas = append(filas, recibida(ejercicio, mes, 30, "G/"+corto+"/"+orden, gestoria, servicios, 18000, opcionesRecibida{}))
		}
	}
	if hasta >= 2 {
		filas = append(filas, recibida(ejercicio, 2, 18, "P-"+corto+"-0092", papeleria, aprovisionamient, 6240, opcionesRecibida{}))
	}
	if ejercicio == 2026 && hasta >= 4 {
		filas = append(filas, recibida(2026, 4, 9, "INF-2026-0311", informatica, "", 142000, opcionesRecibida{bien: "PORTATIL26"}))
	}
	if ejercicio == 2025 {
		filas = append(filas, recibida(2025, 9, 22, "INF-2025-0780", informatica, "", 38900, opcionesRecibida{bien: "MONITOR-25"}))
	}
	return filas
}

func cuotasAutonomos(ejercicio, hasta int) []lroe.GastoSinFactura {
	importe := int64(36710)
	if ejercicio == 2025 {
		importe = 35020
	}
	var filas []lroe.GastoSinFactura
	for mes := 1; mes <= hasta; mes++ {
		ultimo := time.Date(ejercicio, time.Month(mes)+1, 0, 0, 0, 0, 0, time.UTC).Day()
		filas = append(filas, lroe.GastoSinFactura{FechaOperacion: fechaISO(ejercicio, mes, ultimo), Epigrafe: actividad, Concepto: "64201", Linea: 1, Importe: centimosAEuros(importe)})
	}
	return filas
}

func bienes(ejercicio, hasta int) []lroe.AltaBien {
	bien := func(referencia string, mes, dia int, descripcion string, valor string) lroe.AltaBien {
		fecha := fechaISO(ejercicio, mes, dia)
		return lroe.AltaBien{Referencia: referencia, InversionIVA: "N", FechaOperacion: fecha, FechaInicioUtilizacion: fecha, Titulo: "P", TipoBien: "I", Descripcion: descripcion,
			Epigrafe: actividad, PorcentajeAfectacion: "100.00", ValorAmortizableInicial: valor, SistemaAmortizacion: "1"}
	}
	var filas []lroe.AltaBien
	if hasta >= 1 {
		filas = append(filas, lroe.AltaBien{Referencia: "PUESTO-" + strconv.Itoa(ejercicio)[2:], InversionIVA: "N", FechaOperacion: fechaISO(ejercicio, 1, 1), Titulo: "A", TipoBien: "G",
			Descripcion: "Puesto de coworking en alquiler", Epigrafe: actividad})
	}
	if ejercicio == 2025 {
		filas = append(filas, bien("MONITOR-25", 9, 22, "Monitor de 27 pulgadas", "389.00"))
	}
	if ejercicio == 2026 && hasta >= 4 {
		filas = append(filas, bien("PORTATIL26", 4, 9, "Ordenador portátil", "1420.00"))
	}
	return filas
}

func sembrarLibro(m *hacienda.Mundo, o lroe.Obligado, hoy time.Time) error {
	for _, ejercicio := range ejerciciosDelLibro {
		hasta := mesesHasta(ejercicio, hoy)
		anyo := strconv.Itoa(ejercicio)
		for _, e := range emitidas(ejercicio, hasta) {
			if err := m.SembrarEmitida(o, anyo, e); err != nil {
				return fmt.Errorf("emitida %s %s: %w", e.Serie, e.Numero, err)
			}
		}
		for _, b := range bienes(ejercicio, hasta) {
			if err := m.SembrarBien(o, anyo, b); err != nil {
				return fmt.Errorf("bien %s: %w", b.Referencia, err)
			}
		}
		for _, f := range recibidas(ejercicio, hasta) {
			if err := m.SembrarRecibida(o, anyo, f); err != nil {
				return fmt.Errorf("recibida %s: %w", f.Numero, err)
			}
		}
		for _, g := range cuotasAutonomos(ejercicio, hasta) {
			if err := m.SembrarGastoSinFactura(o, anyo, g); err != nil {
				return fmt.Errorf("cuota %s: %w", g.FechaOperacion, err)
			}
		}
	}
	return nil
}
