// Package impresioniva genera los registros RIM y los PDF de los módulos BILA desde el esquema
// oficial fijado (esquema.json y pdf.json). Lo que cada módulo fija en su
// ConstantesModImpModelo va en un perfil: los literales DOC, PAG y CAM de los RIM, las
// plantillas PDF con su huella, cómo se nombran las partidas en las casillas, qué añade el
// motor a Otros para el PDF (en el IVA el resultado, el tipo de declaración, la forma de pago y
// los ejemplares; en el 110 solo la identificación del fichero telemático), si admite el papel
// oficial sin marca de borrador (el módulo IVA lo rechaza con 570.GRV y el 110 lo imprime) y si
// deja en blanco las imágenes B y B2 en vez de rechazarlas (los códigos de barras JPEG del 110,
// que el motor no reproduce).
package impresioniva

import (
	"fmt"
	"strconv"
)

type perfil struct {
	codigoAplicacion           string
	carpetaPlantilla           string
	rutaWMF                    string
	prefijoPagina              string
	referenciaAncho            int
	descripcionModeloEjercicio bool
	partidaEnCAM               bool
	plantillas                 map[string]string
	claveCasilla               func(n int, tipo string) string
	datosPDF                   func(d Datos, c Contexto, p PedidoPDF, total, indice int) Datos
	papelOficial               bool
	imagenesOmitidas           bool
}

var plantillasIVA = map[string]string{
	"YBIVA25.PDF":  "2a87246b4bc3a890c9ab592095104b69de6023f2a3dd94427ed04a6439f774fa",
	"YBIVA25B.PDF": "5d8651ddf80c00461d6e164b8f60e5d90cdcfd489c4a5200efd0a0503606d84f",
}

var plantillas110 = map[string]string{
	"YTM11019.PDF": "db6010293cc303e3a039e76013db3d58ccde9b5dae49e48c8e7e3caec414287a",
}

func perfilIVA(claveCasilla func(n int, tipo string) string) perfil {
	return perfil{
		codigoAplicacion: "YBMIVA25",
		carpetaPlantilla: "YBMIVA25\\V5101\\",
		rutaWMF:          "C:\\BFA\\MOD_IVA\\2017\\MODIMP\\_WMF\\",
		prefijoPagina:    "YB",
		plantillas:       plantillasIVA,
		claveCasilla:     claveCasilla,
		datosPDF:         datosPDF,
	}
}

var perfil110 = perfil{
	codigoAplicacion:           "YTM11019",
	carpetaPlantilla:           "YTM11019\\V5101\\",
	rutaWMF:                    "C:\\BFA\\MOD_110\\XXXX\\MODIMP\\_WMF\\",
	prefijoPagina:              "YT",
	referenciaAncho:            10,
	descripcionModeloEjercicio: true,
	partidaEnCAM:               true,
	plantillas:                 plantillas110,
	claveCasilla:               func(n int, _ string) string { return strconv.Itoa(n) },
	datosPDF:                   datosFicheroPDF,
	papelOficial:               true,
	imagenesOmitidas:           true,
}

var perfiles = map[string]perfil{
	"303": perfilIVA(func(n int, tipo string) string {
		if tipo == "IMPORTE" && n < 10 {
			return fmt.Sprintf("%02d", n)
		}
		return strconv.Itoa(n)
	}),
	"390": perfilIVA(func(n int, _ string) string { return strconv.Itoa(n) }),
	"110": perfil110,
	"111": perfil110,
}

func codigoPartida(modelo string, n int, tipo string) string {
	if p, ok := perfiles[modelo]; ok {
		return p.claveCasilla(n, tipo)
	}
	return strconv.Itoa(n)
}
