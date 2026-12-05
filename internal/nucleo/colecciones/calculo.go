package colecciones

import (
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

var (
	tipoValido    = regexp.MustCompile(`^\d{1,3}(\.\d{1,2})?$`)
	importeValido = regexp.MustCompile(`^-?\d+([.,]\d{1,2})?$`)
	fechaValida   = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// Redondear divide y redondea al entero con las mitades alejándose de cero, como los modelos 303 y 390 y el programa
// de ayuda de Bizkaia redondean cuotas y porcentajes.
func Redondear(numerador, denominador int64) (int64, error) {
	if denominador == 0 {
		return 0, errors.New("división por cero")
	}
	cociente, resto := new(big.Int).QuoRem(big.NewInt(numerador), big.NewInt(denominador), new(big.Int))
	doble := new(big.Int).Mul(new(big.Int).Abs(resto), big.NewInt(2))
	if doble.Cmp(new(big.Int).Abs(big.NewInt(denominador))) >= 0 {
		if (numerador < 0) != (denominador < 0) {
			cociente.Sub(cociente, big.NewInt(1))
		} else {
			cociente.Add(cociente, big.NewInt(1))
		}
	}
	if !cociente.IsInt64() {
		return 0, errors.New("el resultado no cabe")
	}
	return cociente.Int64(), nil
}

// Cuota es la cuota de una base en céntimos a un tipo en % («21», «10», «7.5»), redondeada al céntimo como la redondea
// Hacienda: con las mitades alejándose de cero.
func Cuota(base int64, tipo string) (int64, error) {
	tipo = strings.TrimSpace(tipo)
	if !tipoValido.MatchString(tipo) {
		return 0, fmt.Errorf("el tipo %q no es un porcentaje como \"21\" o \"7.5\"", tipo)
	}
	entero, decimales, _ := strings.Cut(tipo, ".")
	centesimas := new(big.Int)
	centesimas.SetString(entero+(decimales + "00")[:2], 10)
	producto := new(big.Int).Mul(big.NewInt(base), centesimas)
	if !producto.IsInt64() {
		return 0, errors.New("el importe no cabe")
	}
	return Redondear(producto.Int64(), 10000)
}

// Centimos lee un importe escrito en euros, con coma o punto decimal y hasta dos decimales: «1.234,56 €», «1234.56»,
// «-12».
func Centimos(texto string) (int64, error) {
	limpio := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(texto), "€"))
	limpio = strings.ReplaceAll(limpio, " ", "")
	if strings.Contains(limpio, ",") {
		limpio = strings.ReplaceAll(limpio, ".", "")
	} else if strings.Count(limpio, ".") > 1 {
		limpio = strings.ReplaceAll(limpio, ".", "")
	}
	if !importeValido.MatchString(limpio) {
		return 0, fmt.Errorf("%q no es un importe en euros con dos decimales como mucho", texto)
	}
	return int64(importes.Parse(strings.ReplaceAll(limpio, ",", "."))), nil
}

// Euros escribe céntimos como decimal con punto, la forma de los importes en el resto de Kuestor: «1234.56».
func Euros(centimos int64) string {
	return importes.Cents(centimos).String()
}

// Trimestre es el trimestre del IVA de una fecha AAAA-MM-DD: «1T» a «4T».
func Trimestre(fecha string) (string, error) {
	dia, err := time.Parse(time.DateOnly, fecha)
	if err != nil {
		return "", fmt.Errorf("%q no es una fecha AAAA-MM-DD", fecha)
	}
	return fmt.Sprintf("%dT", (int(dia.Month())-1)/3+1), nil
}

// Hipotesis es una anotación que un programa añade al libro solo para calcular qué pasaría: un ingreso o un gasto con
// factura, de una línea. No se guarda ni existe en el LROE.
type Hipotesis struct {
	Tipo       string `json:"tipo" doc:"ingreso o gasto"`
	Fecha      string `json:"fecha" doc:"AAAA-MM-DD: expedición, operación y, en un gasto, recepción"`
	Base       int64  `json:"base" doc:"base imponible, céntimos"`
	TipoIVA    string `json:"tipo_iva,omitempty" doc:"tipo en %, \"21\" si falta"`
	Cuota      *int64 `json:"cuota,omitempty" doc:"céntimos; si falta, la de la base al tipo con el redondeo de Hacienda"`
	Deducible  *int64 `json:"deducible,omitempty" doc:"en un gasto, IVA deducible en céntimos; si falta, toda la cuota"`
	Clave      string `json:"clave,omitempty" doc:"clave de régimen de IVA, \"01\" si falta"`
	BienAfecto string `json:"bien_afecto,omitempty" doc:"en un gasto, \"N\" si falta; \"I\" para un bien de inversión"`
	Epigrafe   string `json:"epigrafe,omitempty"`
	Concepto   string `json:"concepto,omitempty" doc:"en un gasto, código del concepto"`
	NIF        string `json:"nif,omitempty"`
	Nombre     string `json:"nombre,omitempty"`
	Retencion  int64  `json:"retencion,omitempty" doc:"en un ingreso, retención soportada en céntimos"`
	IRPF       *int64 `json:"irpf,omitempty" doc:"ingreso o gasto en el IRPF en céntimos; si falta, la base"`
}

// Anotacion convierte una hipótesis en una anotación del libro con las columnas de la exportación del LROE, para que el
// cálculo del producto la trate como cualquier otra. n la distingue de las demás hipótesis del mismo cálculo.
func (h Hipotesis) Anotacion(n int) (*registros.Lroe, error) {
	if h.Tipo != "ingreso" && h.Tipo != "gasto" {
		return nil, fmt.Errorf("«tipo» tiene que ser ingreso o gasto, no %q", h.Tipo)
	}
	dia, err := time.Parse(time.DateOnly, h.Fecha)
	if err != nil || !fechaValida.MatchString(h.Fecha) {
		return nil, fmt.Errorf("«fecha» tiene que ser AAAA-MM-DD, no %q", h.Fecha)
	}
	tipo := h.TipoIVA
	if tipo == "" {
		tipo = "21"
	}
	cuota, err := Cuota(h.Base, tipo)
	if err != nil {
		return nil, err
	}
	if h.Cuota != nil {
		cuota = *h.Cuota
	}
	clave := h.Clave
	if clave == "" {
		clave = "01"
	}
	irpf := h.Base
	if h.IRPF != nil {
		irpf = *h.IRPF
	}
	euros := func(c int64) string { return importes.Cents(c).Euros() + " €" }
	entero, decimales, _ := strings.Cut(tipo, ".")
	porcentaje := entero + "," + (decimales + "00")[:2] + " %"
	fecha := dia.Format("02/01/2006")
	campos := &jsonorden.Object{}
	numero := fmt.Sprintf("H%d", n)
	estado := "Correcto"
	anotacion := &registros.Lroe{ID: fmt.Sprintf("hipotesis-%d", n), Tipo: h.Tipo, EjercicioDerivadoFecha: dia.Year(), Fecha: h.Fecha,
		CampoFechaOrigen: "Fecha expedición", Numero: &numero, EstadoLroe: &estado, CamposOrigen: campos}
	if h.Tipo == "ingreso" {
		campos.Set("Tipo ID Destinatario", "NIF")
		campos.Set("ID Destinatario", h.NIF)
		campos.Set("Apellidos y Nombre o Razón Social Destinatario", h.Nombre)
		campos.Set("Fecha expedición", fecha)
		campos.Set("Número factura", numero)
		campos.Set("Fecha operación", fecha)
		campos.Set("Importe total", euros(h.Base+cuota))
		campos.Set("Retención soportada", euros(h.Retencion))
		campos.Set("Clave régimen de IVA 1", clave)
		campos.Set("Actividad 1", h.Epigrafe)
		campos.Set("Importe ingreso IRPF/Ganancia patrimonial 1", euros(irpf))
		campos.Set("D.Fact.: Sujeta no exenta.Tipo no exenta 1", "S1")
		campos.Set("D.Fact.: Sujeta no exenta.Base imponible 1", euros(h.Base))
		campos.Set("D.Fact.: Sujeta no exenta.Tipo impositivo 1", porcentaje)
		campos.Set("D.Fact.: Sujeta no exenta.Cuota impuesto 1", euros(cuota))
		campos.Set("Estado", estado)
		return anotacion, nil
	}
	deducible := cuota
	if h.Deducible != nil {
		deducible = *h.Deducible
	}
	bienAfecto := h.BienAfecto
	if bienAfecto == "" {
		bienAfecto = "N"
	}
	campos.Set("Tipo ID Emisor", "NIF")
	campos.Set("ID Emisor", h.NIF)
	campos.Set("Apellidos y Nombre o Razón Social Emisor", h.Nombre)
	campos.Set("Fecha expedición", fecha)
	campos.Set("Número factura", numero)
	campos.Set("Importe total", euros(h.Base+cuota))
	campos.Set("Fecha operación", fecha)
	campos.Set("Fecha recepción", fecha)
	campos.Set("Tipo factura", "F1")
	campos.Set("Clave régimen de IVA 1", clave)
	campos.Set("Actividad 1", h.Epigrafe)
	campos.Set("Adquisición o mejora de un bien de inversión IVA y/o bien afecto IRPF 1", bienAfecto)
	campos.Set("Concepto 1", h.Concepto)
	campos.Set("Inversión sujeto pasivo 1", "N")
	campos.Set("Base imponible 1", euros(h.Base))
	campos.Set("Tipo impositivo 1", porcentaje)
	campos.Set("Cuota IVA soportada 1", euros(cuota))
	campos.Set("Cuota IVA deducible 1", euros(deducible))
	campos.Set("Importe gasto IRPF 1", euros(irpf))
	campos.Set("Estado", estado)
	return anotacion, nil
}
