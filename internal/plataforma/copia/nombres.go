package copia

import (
	"regexp"
	"sort"
	"time"
)

// CopiasAutomaticas es cuántas copias automáticas se conservan en su carpeta; las más antiguas se borran.
const CopiasAutomaticas = 5

var nombreAutomatico = regexp.MustCompile(`^kuestor-automatica-\d{8}-\d{6}\.age$`)

// NombreAutomatico es el nombre del fichero de una copia automática hecha en ese momento.
func NombreAutomatico(t time.Time) string {
	return "kuestor-automatica-" + t.Format("20060102-150405") + ".age"
}

// NombreManual es el nombre que se propone para una copia hecha a mano en ese momento.
func NombreManual(t time.Time) string {
	return "kuestor-" + t.Format("20060102-150405") + ".age"
}

// Sobrantes devuelve, de los nombres de una carpeta, las copias automáticas que sobran para quedarse con las
// conservar más recientes. Lo que no tenga nombre de copia automática no se toca.
func Sobrantes(nombres []string, conservar int) []string {
	var automaticas []string
	for _, nombre := range nombres {
		if nombreAutomatico.MatchString(nombre) {
			automaticas = append(automaticas, nombre)
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(automaticas)))
	if len(automaticas) <= conservar {
		return nil
	}
	return automaticas[conservar:]
}

// Toca dice si corresponde una copia automática: no se ha hecho ninguna, o la última es de otro día en la hora local
// de ahora.
func Toca(ultima string, ahora time.Time) bool {
	if ultima == "" {
		return true
	}
	hecha, err := time.Parse(time.RFC3339, ultima)
	if err != nil {
		return true
	}
	return hecha.In(ahora.Location()).Format(time.DateOnly) != ahora.Format(time.DateOnly)
}
