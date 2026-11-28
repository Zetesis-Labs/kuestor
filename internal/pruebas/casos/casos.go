// Package casos conserva entradas y expectativas trazables de las pruebas fiscales.
package casos

import "embed"

// Archivos incluye los manifiestos y peticiones XML de los casos.
//
//go:embed *.xml *.json
var Archivos embed.FS
