package programa

import "syscall"

// limitarMemoria pone al proceso del programa un tope de memoria de datos que el sistema hace cumplir aunque el
// intérprete esté dentro de una operación que no puede interrumpir. Es RLIMIT_DATA y no RLIMIT_AS porque el runtime
// de Go reserva mucho más espacio de direcciones del que usa.
func limitarMemoria(maximo uint64) {
	tope := &syscall.Rlimit{Cur: maximo, Max: maximo}
	_ = syscall.Setrlimit(syscall.RLIMIT_DATA, tope)
}
