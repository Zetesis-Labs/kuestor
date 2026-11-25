package expedientedeclaracion

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/expedientes"
)

func TestValidarDocumentoPreparadoIVA(t *testing.T) {
	for _, caso := range []struct {
		modelo, nombre string
		datos          []byte
		valido         bool
	}{
		{"303", "modelo-303.303", []byte("PK\x03\x04contenido"), true},
		{"390", "modelo-390.390", []byte("PK\x03\x04contenido"), true},
		{"303", "modelo-303.json", []byte(`{"modelo":"303"}`), true},
		{"390", "modelo-390.pdf", []byte("%PDF-1.4\n"), true},
		{"303", "modelo-390.390", []byte("PK\x03\x04contenido"), false},
		{"390", "modelo-390.390", []byte("no es ZIP"), false},
		{"303", "modelo-303.json", []byte(`{"mal":`), false},
		{"390", "modelo-390.txt", []byte("1390"), false},
	} {
		err := ValidarDocumentoPreparado(caso.modelo, caso.nombre, caso.datos)
		if (err == nil) != caso.valido {
			t.Errorf("%s/%s: válido=%t, error=%v", caso.modelo, caso.nombre, caso.valido, err)
		}
	}
}

func TestVersionPreparadaIVAFalloSegundoDocumentoNoPublicaVersion(t *testing.T) {
	raiz := t.TempDir()
	clave := expedientes.ClaveDeclaracion{NIF: "NIF-PRUEBA", Modelo: "303", Ejercicio: 2026, Periodo: "1T"}
	v, err := expedientes.PrepararVersion(clave, expedientes.Instantanea{Cifras: map[string]string{"36": "0.00"}, CalculoOriginal: json.RawMessage(`{}`)}, "2026-04-01T12:00:00Z", "titular", "", false)
	if err != nil {
		t.Fatal(err)
	}
	documentos := []DocumentoPreparado{{Nombre: "modelo-303.303", Datos: []byte("PK\x03\x04contenido")}, {Nombre: "modelo-303.json", Datos: []byte(`{"modelo":"303"}`)}}
	escrituras := 0
	err = guardarVersionPreparadaConEscritura(raiz, v, documentos, func(ruta string, datos []byte) error {
		escrituras++
		if escrituras == 5 {
			return fmt.Errorf("fallo simulado al guardar segundo documento")
		}
		return crear(ruta, datos)
	})
	if err == nil {
		t.Fatal("fallo del segundo documento ignorado")
	}
	detalle, err := Leer(raiz, clave, nil)
	if err != nil || len(detalle.Versiones) != 0 {
		t.Fatalf("versión parcial visible: %+v, %v", detalle, err)
	}
	if err := GuardarVersionPreparada(raiz, v, documentos); err != nil {
		t.Fatalf("retry con versión idéntica: %v", err)
	}
	detalle, err = Leer(raiz, clave, nil)
	if err != nil || len(detalle.Versiones) != 1 || len(detalle.Versiones[0].Documentos) != 2 {
		t.Fatalf("versión y artefactos no publicados juntos: %+v, %v", detalle, err)
	}
}
