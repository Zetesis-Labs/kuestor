package expedientes

import (
	"fmt"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
)

// Ruta es el fichero de decisiones del titular sobre expedientes, en la carpeta de asistencia de la instancia.
const Ruta = "asistencia/expedientes.json"

const CriterioDecisiones = "Decisiones del titular sobre expedientes de declaración: cerrado (da el periodo por bueno aunque el " +
	"archivo deduzca otra cosa, con una nota que explique por qué) o abierto (vuelve al estado deducido). Un cierre guarda " +
	"el resultado según el libro en el momento de cerrar; si después cambia, el cierre queda desfasado, el expediente " +
	"vuelve a su estado deducido y sus avisos vuelven a la cola hasta que se confirme o se reabra. Cada decisión " +
	"conserva su historial; nunca se borra. Una decisión no cambia el libro ni la declaración: solo lo que el titular " +
	"asume."

// Decision es lo que el titular decidió sobre un expediente. ResultadoLibro es el resultado según el libro cuando se
// cerró: nulo si el expediente no lo tiene o si se reabrió.
type Decision struct {
	Modelo         string   `json:"modelo"`
	Ejercicio      int      `json:"ejercicio"`
	Periodo        string   `json:"periodo"`
	Estado         string   `json:"estado"`
	Nota           string   `json:"nota"`
	ActualizadoEl  string   `json:"actualizado_el"`
	ResultadoLibro *string  `json:"resultado_libro,opcional"`
	Historial      []Cambio `json:"historial"`
}

// Cambio es una entrada del historial de una decisión.
type Cambio struct {
	Estado string `json:"estado"`
	Nota   string `json:"nota"`
	Fecha  string `json:"fecha"`
}

// Archivo es asistencia/expedientes.json.
type Archivo struct {
	Version    int        `json:"version"`
	Criterio   string     `json:"criterio"`
	Decisiones []Decision `json:"decisiones"`
}

// Peticion es lo que el panel manda para decidir sobre un expediente; ResultadoLibro lo pone el servidor al cerrar y
// no se lee del cuerpo.
type Peticion struct {
	Modelo         string  `json:"modelo"`
	Ejercicio      int     `json:"ejercicio"`
	Periodo        string  `json:"periodo"`
	Estado         string  `json:"estado"`
	Nota           string  `json:"nota"`
	ResultadoLibro *string `json:"-"`
}

var estadosDecision = map[string]bool{"cerrado": true, "abierto": true}

// Registrar añade o actualiza la decisión sin perder el historial; devuelve la lista nueva.
func Registrar(decisiones []Decision, p Peticion, hoy string) ([]Decision, error) {
	if err := p.Validar(); err != nil {
		return nil, err
	}
	var resultado *string
	if p.Estado == "cerrado" && p.ResultadoLibro != nil {
		value := *p.ResultadoLibro
		resultado = &value
	}
	result := make([]Decision, 0, len(decisiones)+1)
	found := false
	for _, item := range decisiones {
		if item.Modelo == p.Modelo && item.Ejercicio == p.Ejercicio && item.Periodo == p.Periodo {
			item.Historial = append(append([]Cambio{}, item.Historial...), Cambio{Estado: p.Estado, Nota: p.Nota, Fecha: hoy})
			item.Estado, item.Nota, item.ActualizadoEl, item.ResultadoLibro = p.Estado, p.Nota, hoy, resultado
			found = true
		}
		result = append(result, item)
	}
	if !found {
		result = append(result, Decision{Modelo: p.Modelo, Ejercicio: p.Ejercicio, Periodo: p.Periodo, Estado: p.Estado, Nota: p.Nota,
			ActualizadoEl: hoy, ResultadoLibro: resultado, Historial: []Cambio{{Estado: p.Estado, Nota: p.Nota, Fecha: hoy}}})
	}
	return result, nil
}

// Validar comprueba una petición antes de registrarla: estado conocido, expediente identificado y nota obligatoria al
// cerrar.
func (p Peticion) Validar() error {
	switch {
	case !estadosDecision[p.Estado]:
		return fmt.Errorf("estado %q: debe ser cerrado o abierto", p.Estado)
	case p.Modelo == "" || p.Ejercicio == 0 || p.Periodo == "":
		return fmt.Errorf("faltan modelo, ejercicio o periodo")
	case len(p.Nota) > 2000:
		return fmt.Errorf("la nota no puede pasar de 2000 caracteres")
	case p.Estado == "cerrado" && strings.TrimSpace(p.Nota) == "":
		return fmt.Errorf("cerrar un expediente exige una nota que explique por qué")
	}
	return nil
}

// Presentado dice si un estado deducido de expediente corresponde a una declaración presentada.
func Presentado(estado string) bool {
	switch estado {
	case "presentado", "presentado_difiere", "presentado_pendiente", "verificado":
		return true
	}
	return false
}

// CierreVigente dice si un cierre sigue valiendo para el resultado según el libro de ahora: vale con la misma cifra que
// se guardó al cerrar, o si no la había entonces ni la hay ahora. Una cifra que aparece, desaparece o no se puede leer
// lo deja desfasado.
func CierreVigente(decision Decision, resultadoLibro *string) bool {
	if decision.Estado != "cerrado" {
		return false
	}
	if decision.ResultadoLibro == nil || resultadoLibro == nil {
		return decision.ResultadoLibro == nil && resultadoLibro == nil
	}
	guardado, okGuardado := centimos(*decision.ResultadoLibro)
	actual, okActual := centimos(*resultadoLibro)
	return okGuardado && okActual && guardado == actual
}

func centimos(value string) (importes.Cents, bool) {
	money, err := importes.Money(value)
	if err != nil || money == nil {
		return 0, false
	}
	return importes.Of(money), true
}

func euros(value *string) string {
	if value == nil {
		return "sin cifra"
	}
	return strings.Replace(*value, ".", ",", 1) + " €"
}

// Aplicar superpone las decisiones a los expedientes deducidos: un expediente cerrado por el titular pasa a estado
// cerrado y conserva el deducido en EstadoDerivado; uno abierto se queda como se dedujo pero con la nota, y uno cuyo
// cierre quedó desfasado vuelve al estado deducido con CierreDesfasado.
func Aplicar(expedientes []Expediente, decisiones []Decision) []Expediente {
	byKey := map[string]Decision{}
	for _, item := range decisiones {
		byKey[clave(item.Modelo, item.Ejercicio, item.Periodo)] = item
	}
	result := make([]Expediente, 0, len(expedientes))
	for _, item := range expedientes {
		item.EstadoDerivado = item.Estado
		item.Presentado = Presentado(item.Estado)
		if decision, ok := byKey[clave(item.Modelo, item.Ejercicio, item.Periodo)]; ok {
			item.Decision = decision.Estado
			item.NotaDecision = decision.Nota
			item.DecididoEl = decision.ActualizadoEl
			switch {
			case CierreVigente(decision, item.ResultadoLibro):
				item.Estado = "cerrado"
				item.Siguiente = "Cerrado por el titular el " + fecha(decision.ActualizadoEl) + ": " + decision.Nota
			case decision.Estado == "cerrado":
				item.CierreDesfasado = true
				item.Siguiente = "Cerrado el " + fecha(decision.ActualizadoEl) + " con un resultado según el libro de " + euros(decision.ResultadoLibro) +
					"; ahora es " + euros(item.ResultadoLibro) + ". Confirma el cierre o reábrelo. " + item.Siguiente
			}
		}
		result = append(result, item)
	}
	return result
}
