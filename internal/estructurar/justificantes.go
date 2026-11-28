package estructurar

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/registros"
)

func (b *builder) linkJustificantes(libro *byYear[*registros.Lroe]) {
	expedientes, err := lroeapi.Expedientes(b.root)
	if err != nil {
		fail("%v", err)
	}
	porClave := map[string]*registros.Lroe{}
	for _, anotacion := range libro.all() {
		if anotacion.Tipo != "gasto" || anotacion.CamposOrigen == nil {
			continue
		}
		campo := func(nombre string) string {
			valor, _ := anotacion.CamposOrigen.Get(nombre)
			texto, _ := valor.(string)
			return strings.TrimSpace(texto)
		}
		if !strings.HasPrefix(campo("Subcapítulo"), "2.2") {
			continue
		}
		concepto, _, _ := strings.Cut(campo("Concepto 1"), " - ")
		fecha, epigrafe, linea := campo("Fecha operación"), campo("Actividad 1"), campo("Línea 1")
		if fecha == "" || epigrafe == "" || concepto == "" || linea == "" {
			continue
		}
		clave := strings.Join([]string{"2.2", dayMonthYear(fecha).Format("2006-01-02"), epigrafe, strings.TrimSpace(concepto), linea}, "|")
		porClave[clave] = anotacion
	}
	for _, expediente := range expedientes {
		if expediente.Subcapitulo != "2.2" || len(expediente.Justificantes) == 0 {
			continue
		}
		var fuentes []string
		for _, documento := range expediente.Justificantes {
			ruta := filepath.ToSlash(filepath.Clean(documento.Ruta))
			if ruta != documento.Ruta || !strings.HasPrefix(ruta, lroeapi.CarpetaJustificantesSinFactura+"/") {
				fail("Ruta de justificante inválida en %s: %s", expediente.Carpeta(), documento.Ruta)
			}
			path := b.path(filepath.FromSlash(ruta))
			if _, err := os.Stat(path); err != nil {
				fail("Justificante de %s: %v", expediente.Carpeta(), err)
			}
			fuentes = append(fuentes, b.sources.add(path, "justificante_gasto_sin_factura", documento.SHA256))
		}
		if expediente.Estado == "retirado" {
			continue
		}
		for _, registro := range expediente.Registros {
			anotacion := porClave[registro.Clave]
			if anotacion == nil {
				continue
			}
			for _, fuente := range fuentes {
				anotacion.DocumentosOriginales = append(anotacion.DocumentosOriginales,
					registros.Link{Fuente: fuente, Emparejamiento: "justificante_gasto_sin_factura"})
			}
		}
	}
}
