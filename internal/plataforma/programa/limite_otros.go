//go:build !linux

package programa

func limitarMemoria(uint64) error { return nil }
