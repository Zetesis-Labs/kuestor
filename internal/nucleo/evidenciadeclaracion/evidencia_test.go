package evidenciadeclaracion

import (
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/casillas"
)

func TestJustificanteExigeIdentidadDelObligadoNoDelPresentador(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "303", Ejercicio: 2025, Periodo: "1T"}
	texto := "Modelo 303\nEjercicio 2025\nPeríodo 1T\nNIF presentador: 00000000T\nNúmero de registro: G123456789E\nFecha y hora de presentación: 28/04/2025 10:00:00"
	if got := Analizar(texto, nil, Justificante, clave); got.Valida() {
		t.Fatal("el NIF del presentador no acredita al obligado")
	}
	texto += "\nNIF obligado tributario: 00000001R"
	if got := Analizar(texto, nil, Justificante, clave); got.Valida() {
		t.Fatal("se aceptó el justificante de otro obligado")
	}
	texto = "Modelo 303\nEjercicio 2025\nPeríodo 1T\nNIF obligado tributario: 00000000T\nNúmero de registro: G123456789E\nFecha y hora de presentación: 28/04/2025 10:00:00"
	got := Analizar(texto, nil, Justificante, clave)
	if !got.Valida() || got.Registro != "G123456789E" || got.FechaPresentacion != "2025-04-28 10:00:00" {
		t.Fatalf("justificante válido rechazado: %+v", got)
	}
}

func TestDeclaracionContrastaCasillasYPeriodo(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "303", Ejercicio: 2025, Periodo: "1T"}
	box := "36"
	valores := []casillas.Value{{Casilla: &box, Valor: "120.00"}}
	texto := "Modelo 303\nEjercicio 2025\nPeríodo 2T\nNIF declarante: 00000000T"
	if got := Analizar(texto, valores, Declaracion, clave); got.Valida() {
		t.Fatal("se aceptó otro período")
	}
	texto = "Modelo 303\nEjercicio 2025\nPeríodo 1T\nNIF declarante: 00000000T"
	got := Analizar(texto, valores, Declaracion, clave)
	if !got.Valida() || got.Casillas[box] != "120.00" {
		t.Fatalf("declaración válida rechazada: %+v", got)
	}
	if got.CoincideCifras(map[string]string{"36": "119.00"}) {
		t.Fatal("se aceptó una cifra discrepante")
	}
}

func TestJustificanteNoInventaCamposDeLaClave(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "390", Ejercicio: 2025, Periodo: "ANUAL"}
	got := Analizar("Número de registro: G123456789E\nFecha y hora de presentación: 28/04/2025 10:00:00", nil, Justificante, clave)
	if got.Valida() || got.Observada.Obligado != "" || got.Observada.Modelo != "" || got.Observada.Ejercicio != 0 {
		t.Fatalf("metadatos convertidos en evidencia: %+v", got)
	}
}

func TestJustificanteSinClavePermaneceObservableParaUnionPorRegistro(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "303", Ejercicio: 2025, Periodo: "1T"}
	texto := "Persona interesada\nIFZ / NIF\n00000000T\nNúmero de registro: G123456789E\nFecha y hora de presentación: 28/04/2025 10:00:00"
	got := Analizar(texto, nil, Justificante, clave)
	if !got.Valida() || got.Observada.Modelo != "" || got.Observada.Ejercicio != 0 || got.Observada.Periodo != "" || got.Registro != "G123456789E" {
		t.Fatalf("el justificante incompleto no quedó observable: %+v", got)
	}
	for _, extra := range []string{"\nModelo 390", "\nEjercicio 2024", "\nPeríodo 2T"} {
		if contrastado := Analizar(texto+extra, nil, Justificante, clave); contrastado.Valida() {
			t.Fatalf("se aceptó una contradicción explícita: %+v", contrastado)
		}
	}
}

func TestColumnasDePDFYPersonaInteresada(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "303", Ejercicio: 2025, Periodo: "3T"}
	texto := "303   Impuesto sobre el Valor Añadido\nEjercicio     Período\n2025          TRIM3\nNIF   Apellidos y nombre o razón social\n00000000T     Ejemplo\nPresentador/a\nNIF Apellidos y nombre\n00000001R Otro"
	casilla := "36"
	got := Analizar(texto, []casillas.Value{{Casilla: &casilla, Valor: "0.00"}}, Declaracion, clave)
	if !got.Valida() {
		t.Fatalf("declaración en columnas rechazada: %+v", got)
	}
	justificante := "Modelo 303: IVA\nEjercicio 2025\nPeríodo 3T\nInteresduna / Persona interesada\nIFZ / NIF\n00000000T\nAurkezlea / Persona presentadora\nIFZ / NIF\n00000001R\nNúmero de registro: G123456789E\nFecha y hora de presentación: 28/04/2025 10:00:00"
	got = Analizar(justificante, nil, Justificante, clave)
	if !got.Valida() {
		t.Fatalf("persona interesada rechazada: %+v", got)
	}
}

func TestResumen349NoAceptaImportesDistintos(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "349", Ejercicio: 2025, Periodo: "01"}
	texto := "Modelo 349\nEjercicio 2025\nPeríodo 01\nNIF declarante: 00000000T\nNúmero de operadores: 2\nImporte total de operaciones: 1.234,50"
	got := Analizar(texto, nil, Declaracion, clave)
	if !got.Valida() || got.Resumen349.Total != "1234.50" || !got.Coincide349(Resumen349{Operadores: "2", Total: "1234.50"}) {
		t.Fatalf("resumen 349 rechazado: %+v", got)
	}
	if got.Coincide349(Resumen349{Operadores: "2", Total: "1234.51"}) {
		t.Fatal("se aceptó un total discrepante")
	}
}

func TestResumen349RectificacionesConValoresDeEjemploBizkaia(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "349", Ejercicio: 2026, Periodo: "3T"}
	texto := "Modelo 349\nEjercicio 2026\nPeríodo 3T\nNIF declarante: 00000000T\n" +
		"Nº total de operadores intracomunitarios: 0\n" +
		"Importe de las operaciones intracomunitarias: 0,00\n" +
		"Nº total de operadores intracomunitarios con rectificaciones: 1\n" +
		"Importe de las rectificaciones: 2.841,91"
	esperado := Resumen349{Operadores: "0", Total: "0.00", Rectificaciones: "1", BaseRectificaciones: "2841.91"}
	got := Analizar(texto, nil, Declaracion, clave)
	if !got.Valida() || got.Resumen349 != esperado || !got.Coincide349(esperado) {
		t.Fatalf("resumen de rectificación rechazado: %+v", got)
	}
	if got.Coincide349(Resumen349{Operadores: "0", Total: "0.00", Rectificaciones: "1", BaseRectificaciones: "6297.16"}) {
		t.Fatal("la base antes declarada se confundió con la rectificada")
	}
	if got.Coincide349(Resumen349{Operadores: "0", Total: "0.00", Rectificaciones: "2", BaseRectificaciones: "2841.91"}) {
		t.Fatal("se aceptó otro número de rectificaciones")
	}
	if got.Coincide349(Resumen349{Operadores: "0", Total: "0.00", Rectificaciones: "1"}) {
		t.Fatal("se aceptó un antecedente sin base de rectificación")
	}
	if got.Coincide349(Resumen349{Operadores: "0", Total: "0.00"}) {
		t.Fatal("el resumen antiguo sin campos de rectificación aceptó rectificaciones positivas")
	}
	got = Analizar(strings.ReplaceAll(texto, "\nImporte de las rectificaciones: 2.841,91", ""), nil, Declaracion, clave)
	if got.Coincide349(esperado) {
		t.Fatal("la ausencia de base rectificada se convirtió en cero o conformidad")
	}
	got = Analizar(texto+"\nImporte de las rectificaciones: 6.297,16", nil, Declaracion, clave)
	if got.Valida() || got.Coincide349(esperado) {
		t.Fatalf("se aceptó una base de rectificación contradictoria: %+v", got)
	}
}

func TestResumen349LeeCasillasDelImpresoYNoElBorrador(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "349", Ejercicio: 2026, Periodo: "3T"}
	texto := "Modelo 349\nEjercicio 2026\nPeríodo 3T\nNIF declarante: 00000000T\n" +
		"Nº total de operadores intracomunitarios\nImporte de las operaciones intracomunitarias\n" +
		"Nº total de operadores intracomunitarios con rectificaciones\nImporte de las rectificaciones"
	casilla := func(numero, importe string) casillas.Value {
		return casillas.Value{Pagina: 1, Casilla: &numero, Valor: importe}
	}
	valores := []casillas.Value{casilla("01", "0"), casilla("02", "0.00"), casilla("03", "1"), casilla("04", "2841.91")}
	esperado := Resumen349{Operadores: "0", Total: "0.00", Rectificaciones: "1", BaseRectificaciones: "2841.91"}
	got := Analizar(texto, valores, Declaracion, clave)
	if !got.Valida() || !got.Coincide349(esperado) {
		t.Fatalf("casillas del resumen 349 no contrastadas: %+v", got)
	}
	got = Analizar(texto+"\nEjemplar no válido para su presentación", valores, Declaracion, clave)
	if got.Valida() || got.Coincide349(esperado) {
		t.Fatal("el borrador se convirtió en presentación verificada")
	}
}

func TestDeclaracionConRegistrosContradictoriosNoVerifica(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "303", Ejercicio: 2025, Periodo: "1T"}
	box := "36"
	texto := "Modelo 303\nEjercicio 2025\nPeríodo 1T\nNIF declarante: 00000000T\nNúmero de registro: G123456789E\nNúmero de registro: G987654321E"
	got := Analizar(texto, []casillas.Value{{Casilla: &box, Valor: "1.00"}}, Declaracion, clave)
	if got.Valida() || got.Registro == "" {
		t.Fatalf("dos registros contradictorios aceptados o perdidos: %+v", got)
	}
}

func TestEncabezadosContradictoriosBloquean(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "303", Ejercicio: 2025, Periodo: "1T"}
	texto := "Modelo 303\n390 Impuesto sobre el Valor Añadido\nEjercicio 2025\nPeríodo 1T\nNIF declarante: 00000000T"
	box := "36"
	got := Analizar(texto, []casillas.Value{{Casilla: &box, Valor: "1.00"}}, Declaracion, clave)
	if got.Valida() {
		t.Fatalf("modelos contradictorios aceptados: %+v", got)
	}
}

func TestBorradorNoSeAceptaComoDeclaracionPresentada(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "303", Ejercicio: 2025, Periodo: "1T"}
	box := "36"
	texto := "Modelo 303\nEjercicio 2025\nPeríodo 1T\nNIF declarante: 00000000T\nEjemplar no válido para su presentación"
	if got := Analizar(texto, []casillas.Value{{Casilla: &box, Valor: "1.00"}}, Declaracion, clave); got.Valida() {
		t.Fatal("un borrador se aceptó como declaración presentada")
	}
}

func TestUnJustificanteConAnexoPuedeAportarAmbosPapeles(t *testing.T) {
	clave := Clave{Obligado: "00000000T", Modelo: "303", Ejercicio: 2025, Periodo: "3T"}
	texto := "Modelo 303\nPersona interesada\nIFZ / NIF\n00000000T\nNúmero de registro: G123456789E\nFecha y hora de presentación: 28/04/2025 10:00:00\nEjercicio Período\nAutoliquidación"
	palabras := []casillas.Word{
		{Pagina: 3, X: 35, Y: 134, Texto: "Ejercicio"}, {Pagina: 3, X: 146, Y: 134, Texto: "Período"},
		{Pagina: 3, X: 41, Y: 153, Texto: "2025"}, {Pagina: 3, X: 153, Y: 153, Texto: "TRIM3"},
	}
	box := "36"
	valores := []casillas.Value{{Casilla: &box, Valor: "120.00"}}
	declaracion := AnalizarConPalabras(texto, palabras, valores, Declaracion, clave)
	justificante := AnalizarConPalabras(texto, palabras, valores, Justificante, clave)
	if !declaracion.Valida() || !justificante.Valida() || declaracion.Registro == "" || declaracion.Registro != justificante.Registro || !declaracion.CoincideCifras(map[string]string{"36": "120.00"}) {
		t.Fatalf("anexo y justificante del mismo PDF no se pudieron contrastar: declaración %+v, justificante %+v", declaracion, justificante)
	}
	palabras[3].Texto = "TRIM2"
	if got := AnalizarConPalabras(texto, palabras, valores, Justificante, clave); got.Valida() {
		t.Fatalf("se aceptó otro período en el anexo: %+v", got)
	}
}
