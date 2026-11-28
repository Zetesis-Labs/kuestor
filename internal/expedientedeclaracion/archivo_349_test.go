package expedientedeclaracion

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
)

func TestVersionPreparada349FalloAMitadNoPublicaVersionParcial(t *testing.T) {
	raiz := t.TempDir()
	clave := expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "349", Ejercicio: 2026, Periodo: "2T"}
	instantanea := expedientes.Instantanea{Cifras: map[string]string{"operadores": "1", "total": "1000.00", "rectificaciones": "0", "base_rectificaciones": "0.00"}, CalculoOriginal: json.RawMessage(`{}`)}
	v, err := expedientes.PrepararVersion(clave, instantanea, "2026-07-01T12:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	documentos := []DocumentoPreparado{
		{Nombre: "modelo-349.txt", Datos: []byte("1349 soporte sintético")},
		{Nombre: "modelo-349.json", Datos: []byte(`{"modelo":"349"}`)},
		{Nombre: "modelo-349.349", Datos: []byte("PK\x03\x04contenido")},
	}
	for fallo := 1; fallo <= 7; fallo++ {
		escrituras := 0
		err := guardarVersionPreparadaConEscritura(raiz, v, documentos, func(ruta string, datos []byte) error {
			escrituras++
			if escrituras == fallo {
				return fmt.Errorf("fallo simulado en la escritura %d", fallo)
			}
			return crear(ruta, datos)
		})
		if err == nil {
			t.Fatalf("escritura %d: el fallo se ignoró", fallo)
		}
		detalle, err := Leer(raiz, clave, nil)
		if err != nil || len(detalle.Versiones) != 0 {
			t.Fatalf("escritura %d: versión parcial visible: %+v, %v", fallo, detalle, err)
		}
		entradas, err := os.ReadDir(filepath.Join(raiz, Carpeta, "349-2026-2T"))
		if err != nil {
			t.Fatal(err)
		}
		for _, entrada := range entradas {
			if strings.HasPrefix(entrada.Name(), ".pendiente") {
				t.Fatalf("escritura %d: quedó un directorio temporal %s", fallo, entrada.Name())
			}
		}
	}
	if err := GuardarVersionPreparada(raiz, v, documentos); err != nil {
		t.Fatalf("reintento con la misma versión: %v", err)
	}
	detalle, err := Leer(raiz, clave, nil)
	if err != nil || len(detalle.Versiones) != 1 || len(detalle.Versiones[0].Documentos) != 3 || len(detalle.Versiones[0].Hechos) != 3 {
		t.Fatalf("versión y documentos no publicados juntos: %+v, %v", detalle, err)
	}
	for _, hecho := range detalle.Versiones[0].Hechos {
		if hecho.Tipo != "documento_preparado" || hecho.Momento != v.Momento || hecho.Actor != v.Actor {
			t.Fatalf("hecho sin el instante y actor de la versión: %+v", hecho)
		}
	}
}
