package modelos

import (
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

const Fuente303 = "https://www.batuz.eus/fitxategiak/batuz/lroe/reglas%20_borrador_303_cas_v1.0.4.pdf"
const Fuente390 = "https://www.batuz.eus/fitxategiak/batuz/lroe/reglas_borrador_390_cas_v1.0.3.pdf"

var casillasDePorcentaje = map[string][]string{"303": {"32"}, "390": {"84", "88", "103", "195"}}

// EsPorcentaje dice si una casilla de un modelo es un porcentaje y no un importe.
func EsPorcentaje(modelo, casilla string) bool {
	return slices.Contains(casillasDePorcentaje[modelo], casilla)
}

func codigo(valor string) string {
	partes := strings.Fields(valor)
	if len(partes) == 0 {
		return ""
	}
	return partes[0]
}

func importacion(record *registros.Lroe) bool {
	tipo := codigo(field(record, "Tipo factura"))
	if tipo != "F5" && tipo != "LC" {
		return false
	}
	if codigo(field(record, "Clave régimen de IVA 1")) != "01" {
		return false
	}
	for _, item := range lines(record) {
		if codigo(field(record, "Inversión sujeto pasivo "+item.index)) != "N" || codigo(field(record, "Recargo de equivalencia o Régimen simplificado "+item.index)) != "N" {
			return false
		}
	}
	return len(lines(record)) > 0
}

func inversion(record *registros.Lroe) bool {
	if clave09(record) || rectifying(record) {
		return false
	}
	tipo := codigo(field(record, "Tipo factura"))
	if tipo != "F1" && tipo != "F3" && tipo != "F4" && tipo != "F6" {
		return false
	}
	if codigo(field(record, "Clave régimen de IVA 1")) != "01" {
		return false
	}
	for _, item := range lines(record) {
		if codigo(field(record, "Inversión sujeto pasivo "+item.index)) == "S" && codigo(field(record, "Recargo de equivalencia o Régimen simplificado "+item.index)) == "N" {
			return true
		}
	}
	return false
}

// FechaDeduccion aplica recepción y operación a las facturas recibidas y el período registrado a los bienes.
func FechaDeduccion(record *registros.Lroe) string {
	if record.Tipo == "bien" && record.FechaIva != "" {
		return record.FechaIva
	}
	if record.Tipo != "gasto" {
		return record.Fecha
	}
	recepcion := fechaCampo(record, "Fecha recepción")
	if recepcion == "" {
		recepcion = record.Fecha
	}
	return max(recepcion, fechaCampo(record, "Fecha operación"))
}

// FechaDevengo conserva el criterio de neutralidad para adquisiciones deducibles al cien por cien.
func FechaDevengo(record *registros.Lroe) string {
	if record.Tipo == "gasto" {
		if !clave09(record) && !tieneInversion(record) {
			return FechaDeduccion(record)
		}
		integro := true
		for _, item := range lines(record) {
			integro = integro && item.supported == item.deductible
		}
		if integro {
			return FechaDeduccion(record)
		}
	}
	if record.Tipo == "ingreso" && rectifying(record) {
		return record.Fecha
	}
	if fecha := fechaCampo(record, "Fecha operación"); fecha != "" {
		return fecha
	}
	return record.Fecha
}

func fechaCampo(record *registros.Lroe, clave string) string {
	valor := strings.TrimSpace(field(record, clave))
	if fecha, err := time.Parse("02/01/2006", valor); err == nil {
		return fecha.Format("2006-01-02")
	}
	if fecha, err := time.Parse("2006-01-02", valor); err == nil {
		return fecha.Format("2006-01-02")
	}
	return ""
}

func tieneInversion(record *registros.Lroe) bool {
	for _, item := range lines(record) {
		if codigo(field(record, "Inversión sujeto pasivo "+item.index)) == "S" {
			return true
		}
	}
	return false
}

type periodo struct{ ejercicio, trimestre int }

func (p *periodo) incluye(fecha string) bool {
	if p == nil {
		return true
	}
	valor, err := time.Parse("2006-01-02", fecha)
	return err == nil && valor.Year() == p.ejercicio && (int(valor.Month())-1)/3+1 == p.trimestre
}

// Simular303Periodo recompone un período desde todas las anotaciones disponibles, separando devengo y deducción.
func Simular303Periodo(rows []*registros.Lroe, ejercicio, trimestre int, compensacion importes.Cents, origen string) Simulacion {
	return simular303(rows, compensacion, origen, rows, &periodo{ejercicio, trimestre})
}

func regimenNoAdmitido(record *registros.Lroe) bool {
	if record.CamposOrigen == nil {
		return false
	}
	for _, key := range record.CamposOrigen.Keys() {
		valor := field(record, key)
		if strings.HasPrefix(key, "Clave régimen de IVA ") {
			clave := codigo(valor)
			if clave != "" && clave != "01" && clave != "09" && clave != "04" && clave != "12" {
				return true
			}
		}
		if strings.HasPrefix(key, "Recargo de equivalencia o Régimen simplificado ") && codigo(valor) == "S" {
			return true
		}
		if strings.Contains(strings.ToLower(key), "prorrata") && strings.TrimSpace(valor) != "" && valor != "N" {
			return true
		}
	}
	return false
}

func ingresoNoAdmitido(record *registros.Lroe) bool {
	if regimenNoAdmitido(record) {
		return true
	}
	if record.CamposOrigen == nil {
		return true
	}
	for _, key := range record.CamposOrigen.Keys() {
		valor := field(record, key)
		if strings.Contains(strings.ToLower(key), "tipo no exenta") && codigo(valor) == "S2" {
			return true
		}
		if (strings.Contains(strings.ToLower(key), "exenta.base") || strings.Contains(strings.ToLower(key), "no sujeta.importe")) && !strings.Contains(strings.ToLower(key), "no exenta") && money(record, key) != 0 {
			return true
		}
		if strings.Contains(strings.ToLower(key), "cuota recargo") && money(record, key) != 0 {
			return true
		}
	}
	return len(lines(record)) == 0
}

func limitacionesDeclaradas(modelo string, casillas *jsonorden.Object) []string {
	if casillas == nil {
		return nil
	}
	claves := map[string]string{"186": "criterio de caja", "187": "destinatario de criterio de caja", "101": "prorrata general", "102": "prorrata especial", "02": "devolución mensual"}
	porcentaje := "32"
	if modelo == "390" {
		claves = map[string]string{"186": "criterio de caja", "187": "destinatario de criterio de caja", "193": "prorrata general", "194": "prorrata especial", "02": "solicitud de devolución"}
		porcentaje = "88"
	}
	pendientes := []string{}
	for _, clave := range slices.Sorted(maps.Keys(claves)) {
		valor, _ := casillas.Get(clave)
		texto, _ := valor.(string)
		if texto == "X" || texto == "S" || texto == "Sí" || texto == "1" {
			pendientes = append(pendientes, claves[clave])
		}
	}
	if valor := declared(casillas, porcentaje); valor != nil && importes.Parse(*valor) != 10000 {
		pendientes = append(pendientes, "tributación distinta del 100 % en Bizkaia")
	}
	return pendientes
}
