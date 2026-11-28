// Package intercambioiva valida el contenedor JSON sin sustituciones ambiguas de campos.
package intercambioiva

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ValidarJSON rechaza nombres repetidos, codificación inválida y contenidos concatenados.
func ValidarJSON(datos []byte) error {
	if !utf8.Valid(datos) {
		return fmt.Errorf("intercambio: UTF-8 inválido")
	}
	if err := escapes(datos); err != nil {
		return err
	}
	d := json.NewDecoder(bytes.NewReader(datos))
	d.UseNumber()
	if err := valor(d, 0); err != nil {
		return err
	}
	if _, err := d.Token(); err != io.EOF {
		return fmt.Errorf("intercambio: datos tras el contenedor")
	}
	return nil
}

func valor(d *json.Decoder, profundidad int) error {
	if profundidad > 100 {
		return fmt.Errorf("intercambio: anidamiento excesivo")
	}
	t, err := d.Token()
	if err != nil {
		return err
	}
	delim, ok := t.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		claves := map[string]bool{}
		for d.More() {
			t, err := d.Token()
			if err != nil {
				return err
			}
			clave, ok := t.(string)
			if !ok {
				return fmt.Errorf("intercambio: nombre de campo inválido")
			}
			normal := strings.ToLower(clave)
			if claves[normal] {
				return fmt.Errorf("intercambio: campo duplicado %q", clave)
			}
			claves[normal] = true
			if err := valor(d, profundidad+1); err != nil {
				return err
			}
		}
	case '[':
		for d.More() {
			if err := valor(d, profundidad+1); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("intercambio: delimitador inesperado")
	}
	_, err = d.Token()
	return err
}

// ValidarTexto evita que el codificador JSON reemplace bytes inválidos por U+FFFD.
func ValidarTexto(dato any) error { return texto(reflect.ValueOf(dato)) }

func texto(v reflect.Value) error {
	switch v.Kind() {
	case reflect.String:
		if !utf8.ValidString(v.String()) {
			return fmt.Errorf("intercambio: texto UTF-8 inválido")
		}
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			return texto(v.Elem())
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if err := texto(v.Field(i)); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if err := texto(v.Index(i)); err != nil {
				return err
			}
		}
	case reflect.Map:
		iter := v.MapRange()
		for iter.Next() {
			if err := texto(iter.Key()); err != nil {
				return err
			}
			if err := texto(iter.Value()); err != nil {
				return err
			}
		}
	}
	return nil
}

func escapes(datos []byte) error {
	for i := 0; i+1 < len(datos); i++ {
		if datos[i] != 92 {
			continue
		}
		if datos[i+1] != 'u' || i+6 > len(datos) {
			i++
			continue
		}
		n, err := strconv.ParseUint(string(datos[i+2:i+6]), 16, 16)
		if err != nil {
			return fmt.Errorf("intercambio: escape Unicode inválido")
		}
		if n >= 0xd800 && n <= 0xdbff {
			if i+12 > len(datos) || datos[i+6] != 92 || datos[i+7] != 'u' {
				return fmt.Errorf("intercambio: par Unicode incompleto")
			}
			bajo, err := strconv.ParseUint(string(datos[i+8:i+12]), 16, 16)
			if err != nil || bajo < 0xdc00 || bajo > 0xdfff {
				return fmt.Errorf("intercambio: par Unicode inválido")
			}
			i += 11
		} else {
			if n >= 0xdc00 && n <= 0xdfff {
				return fmt.Errorf("intercambio: par Unicode incompleto")
			}
			i += 5
		}
	}
	return nil
}
