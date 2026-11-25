// Package jsonorden lee y escribe los JSON del archivo como lo hacía Python: claves en orden de inserción,
// números con su literal y el formato de json.dumps(ensure_ascii=False, indent=2).
package jsonorden

import (
	"bytes"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type Object struct {
	keys   []string
	values map[string]any
}

func (o *Object) Set(key string, value any) {
	if o.values == nil {
		o.values = map[string]any{}
	}
	if _, ok := o.values[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.values[key] = value
}

func (o *Object) Get(key string) (any, bool) {
	if o == nil {
		return nil, false
	}
	value, ok := o.values[key]
	return value, ok
}

func (o *Object) Keys() []string {
	if o == nil {
		return nil
	}
	return o.keys
}

func (o *Object) Len() int { return len(o.Keys()) }

func (o *Object) UnmarshalJSON(data []byte) error {
	value, err := Decode(data)
	if err != nil {
		return err
	}
	decoded, ok := value.(*Object)
	if !ok {
		return errors.New("se esperaba un objeto JSON")
	}
	*o = *decoded
	return nil
}

func Decode(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := decodeValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("datos después del valor JSON")
	}
	return value, nil
}

func decodeValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch token {
	case json.Delim('{'):
		object := &Object{}
		for decoder.More() {
			key, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			value, err := decodeValue(decoder)
			if err != nil {
				return nil, err
			}
			object.Set(key.(string), value)
		}
		_, err := decoder.Token()
		return object, err
	case json.Delim('['):
		list := []any{}
		for decoder.More() {
			value, err := decodeValue(decoder)
			if err != nil {
				return nil, err
			}
			list = append(list, value)
		}
		_, err := decoder.Token()
		return list, err
	}
	return token, nil
}

func Truthy(value any) bool {
	switch v := value.(type) {
	case nil:
		return false
	case string:
		return v != ""
	case bool:
		return v
	case json.Number:
		number, err := v.Float64()
		return err != nil || number != 0
	case []any:
		return len(v) > 0
	case *Object:
		return v.Len() > 0
	}
	return true
}

var (
	numberType = reflect.TypeFor[json.Number]()
	textType   = reflect.TypeFor[encoding.TextMarshaler]()
	objectType = reflect.TypeFor[*Object]()
)

func Marshal(value any) []byte {
	var buffer bytes.Buffer
	encode(&buffer, reflect.ValueOf(value), 0)
	return buffer.Bytes()
}

type member struct {
	key   string
	value reflect.Value
}

func encode(b *bytes.Buffer, v reflect.Value, depth int) {
	if !v.IsValid() {
		b.WriteString("null")
		return
	}
	if v.Type() == objectType {
		if v.IsNil() {
			b.WriteString("null")
			return
		}
		object := v.Interface().(*Object)
		members := make([]member, 0, object.Len())
		for _, key := range object.keys {
			members = append(members, member{key, reflect.ValueOf(object.values[key])})
		}
		encodeMembers(b, members, depth)
		return
	}
	if v.Type() == numberType {
		b.WriteString(v.String())
		return
	}
	if v.Type().Implements(textType) && v.CanInterface() {
		text, err := v.Interface().(encoding.TextMarshaler).MarshalText()
		if err != nil {
			panic(err)
		}
		writeString(b, string(text))
		return
	}
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		if v.IsNil() {
			b.WriteString("null")
			return
		}
		encode(b, v.Elem(), depth)
	case reflect.Struct:
		encodeMembers(b, structMembers(v, nil), depth)
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			panic(fmt.Sprintf("jsonorden: mapa sin claves de texto: %s", v.Type()))
		}
		keys := v.MapKeys()
		slices.SortFunc(keys, func(x, y reflect.Value) int { return strings.Compare(x.String(), y.String()) })
		members := make([]member, 0, len(keys))
		for _, key := range keys {
			members = append(members, member{key.String(), v.MapIndex(key)})
		}
		encodeMembers(b, members, depth)
	case reflect.Slice, reflect.Array:
		if v.Len() == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteString("[")
		for i := range v.Len() {
			if i > 0 {
				b.WriteString(",")
			}
			newline(b, depth+1)
			encode(b, v.Index(i), depth+1)
		}
		newline(b, depth)
		b.WriteString("]")
	case reflect.String:
		writeString(b, v.String())
	case reflect.Bool:
		b.WriteString(strconv.FormatBool(v.Bool()))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		b.WriteString(strconv.FormatInt(v.Int(), 10))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		b.WriteString(strconv.FormatUint(v.Uint(), 10))
	case reflect.Float32, reflect.Float64:
		b.WriteString(FloatRepr(v.Float()))
	default:
		panic(fmt.Sprintf("jsonorden: tipo sin orden definido: %s", v.Type()))
	}
}

func structMembers(v reflect.Value, members []member) []member {
	for i := range v.NumField() {
		field, value := v.Type().Field(i), v.Field(i)
		if field.Anonymous && field.Type.Kind() == reflect.Struct {
			members = structMembers(value, members)
			continue
		}
		if field.Anonymous && field.Type.Kind() == reflect.Pointer && field.Type.Elem().Kind() == reflect.Struct {
			if !value.IsNil() {
				members = structMembers(value.Elem(), members)
			}
			continue
		}
		if !field.IsExported() {
			continue
		}
		name, options, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			continue
		}
		if name == "" {
			name = field.Name
		}
		if options == "opcional" && value.IsZero() {
			continue
		}
		members = append(members, member{name, value})
	}
	return members
}

func encodeMembers(b *bytes.Buffer, members []member, depth int) {
	if len(members) == 0 {
		b.WriteString("{}")
		return
	}
	b.WriteString("{")
	for i, m := range members {
		if i > 0 {
			b.WriteString(",")
		}
		newline(b, depth+1)
		writeString(b, m.key)
		b.WriteString(": ")
		encode(b, m.value, depth+1)
	}
	newline(b, depth)
	b.WriteString("}")
}

func newline(b *bytes.Buffer, depth int) {
	b.WriteByte('\n')
	b.WriteString(strings.Repeat("  ", depth))
}

func writeString(b *bytes.Buffer, s string) {
	b.WriteByte('"')
	for _, r := range s {
		switch r {
		case '"':
			b.WriteString(`\"`)
		case '\\':
			b.WriteString(`\\`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '\b':
			b.WriteString(`\b`)
		case '\f':
			b.WriteString(`\f`)
		default:
			if r < 0x20 {
				fmt.Fprintf(b, `\u%04x`, r)
			} else {
				b.WriteRune(r)
			}
		}
	}
	b.WriteByte('"')
}

// FloatRepr reproduce repr(float) de Python: dígitos mínimos, «.0» en los enteros y notación científica
// fuera de [1e-4, 1e16).
func FloatRepr(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	}
	scientific := strconv.FormatFloat(f, 'e', -1, 64)
	mantissa, exponent, _ := strings.Cut(scientific, "e")
	power, _ := strconv.Atoi(exponent)
	if power < -4 || power >= 16 {
		sign := "+"
		if power < 0 {
			sign, power = "-", -power
		}
		return fmt.Sprintf("%se%s%02d", mantissa, sign, power)
	}
	fixed := strconv.FormatFloat(f, 'f', -1, 64)
	if !strings.Contains(fixed, ".") {
		fixed += ".0"
	}
	return fixed
}
