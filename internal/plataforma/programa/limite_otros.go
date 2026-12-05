//go:build !linux

package programa

// limitarMemoria no tiene tope del sistema fuera de Linux: el proceso del programa solo cuenta con el límite del
// recolector y con que el padre lo mata al pasar de tiempo.
func limitarMemoria(uint64) {}
