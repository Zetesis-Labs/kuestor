package programa

import (
	"fmt"
	"syscall"
)

func limitarMemoria(maximo uint64) error {
	if err := syscall.Setrlimit(syscall.RLIMIT_DATA, &syscall.Rlimit{Cur: maximo, Max: maximo}); err != nil {
		return fmt.Errorf("no se pudo poner el tope de memoria al proceso del programa: %w", err)
	}
	return nil
}
