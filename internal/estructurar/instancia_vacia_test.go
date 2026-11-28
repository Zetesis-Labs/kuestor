package estructurar

import (
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/arbol"
)

func TestUnArbolReciénInicializadoProduceUnDatosVacio(t *testing.T) {
	root := t.TempDir()
	if _, err := arbol.Inicializar(root); err != nil {
		t.Fatal(err)
	}
	products, err := Build(root)
	if err != nil {
		t.Fatal(err)
	}
	var indice *index
	for _, p := range products {
		if p.Name == "indice.json" {
			value := p.Value.(index)
			indice = &value
		}
	}
	if indice == nil || len(indice.Ejercicios) != 0 || indice.Corte != "" {
		t.Fatalf("índice de una instancia vacía: %+v", indice)
	}
	for _, p := range products {
		if p.Name == "documentos-nas.json" {
			if catalog := p.Value.(nasCatalog); len(catalog.Registros) != 0 || catalog.Resumen == nil {
				t.Fatalf("NAS sin inventario: %+v", catalog)
			}
		}
	}
}

func TestUnaFuenteDeAsistenciaLlevaSuEjercicioModeloYPeriodoEnElIndice(t *testing.T) {
	root := t.TempDir()
	if _, err := arbol.Inicializar(root); err != nil {
		t.Fatal(err)
	}
	escribir(t, root, "originales/sede/justificante.pdf", "%PDF-1.4 prueba")
	escribir(t, root, "originales/sede/alta.pdf", "%PDF-1.4 alta")
	escribir(t, root, "asistencia/fuentes.json", `{"version":1,"fuentes":{
		"iva_3t":{"tipo":"documento_original","ruta":"originales/sede/justificante.pdf","ejercicio":2026,"modelo":"303","periodo":"3T"},
		"alta":{"tipo":"documento_original","ruta":"originales/sede/alta.pdf"}}}`)
	b := &builder{root: root, sources: newSources(root)}
	documents, _ := b.loadDocuments()
	con := documents.get(yearKey{true, 2026})
	if len(con) != 1 || con[0].EjercicioCatalogado == nil || *con[0].EjercicioCatalogado != 2026 ||
		con[0].ModeloCatalogado == nil || *con[0].ModeloCatalogado != "303" || con[0].PeriodoCatalogado == nil || *con[0].PeriodoCatalogado != "3T" {
		t.Fatalf("documento de 2026: %+v", con)
	}
	sin := documents.get(yearKey{})
	if len(sin) != 1 || sin[0].EjercicioCatalogado != nil || sin[0].ModeloCatalogado != nil {
		t.Fatalf("documento sin ejercicio: %+v", sin)
	}
}
