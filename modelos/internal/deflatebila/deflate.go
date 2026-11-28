// Package deflatebila reproduce el flujo DEFLATE sin envoltura del ZIP de BILA.
package deflatebila

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"modernc.org/libc"
	"modernc.org/libz"
)

// Comprimir reproduce la compresión raw DEFLATE de ZipOutputStream de Java 8.
func Comprimir(datos []byte) (comprimidos []byte, err error) {
	if uint64(len(datos)) > uint64(^uint32(0)) {
		return nil, fmt.Errorf("entrada DEFLATE supera 4 GiB")
	}

	tls := libc.NewTLS()
	defer tls.Close()
	var fijados runtime.Pinner
	defer fijados.Unpin()
	flujo := new(libz.Tz_stream)
	fijados.Pin(flujo)
	estado := uintptr(unsafe.Pointer(flujo))

	version := libz.XzlibVersion(tls)
	const metodo, ventana, memoria, estrategia = 8, -15, 8, 0
	if codigo := libz.XdeflateInit2_(tls, estado, 6, metodo, ventana, memoria, estrategia, version, int32(unsafe.Sizeof(libz.Tz_stream{}))); codigo != 0 {
		return nil, fmt.Errorf("iniciar DEFLATE: código zlib %d", codigo)
	}
	defer func() {
		if codigo := libz.XdeflateEnd(tls, estado); codigo != 0 {
			err = errors.Join(err, fmt.Errorf("cerrar DEFLATE: código zlib %d", codigo))
		}
	}()

	limite := uint64(libz.XdeflateBound_z(tls, estado, libz.Tz_size_t(len(datos))))
	if limite == 0 || limite > uint64(^uint32(0)) || limite > uint64(int(^uint(0)>>1)) {
		return nil, fmt.Errorf("tamaño DEFLATE excede el límite de memoria")
	}
	entrada := datos
	if len(entrada) == 0 {
		entrada = []byte{0}
	}
	fijados.Pin(&entrada[0])
	salida := make([]byte, int(limite))
	fijados.Pin(&salida[0])

	flujo.Fnext_in = uintptr(unsafe.Pointer(&entrada[0]))
	flujo.Favail_in = uint32(len(datos))
	flujo.Fnext_out = uintptr(unsafe.Pointer(&salida[0]))
	flujo.Favail_out = uint32(limite)
	codigo := libz.Xdeflate(tls, estado, 4)
	runtime.KeepAlive(entrada)
	runtime.KeepAlive(salida)
	runtime.KeepAlive(flujo)
	if codigo != 1 {
		return nil, fmt.Errorf("comprimir DEFLATE: código zlib %d", codigo)
	}
	if flujo.Favail_in != 0 || uint64(flujo.Ftotal_out) > limite {
		return nil, fmt.Errorf("DEFLATE no consumió toda la entrada")
	}
	return salida[:int(flujo.Ftotal_out)], nil
}
