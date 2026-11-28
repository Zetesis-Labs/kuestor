package verificacion

import (
	"encoding/json"
	"fmt"
	"strings"
	"unicode"

	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
)

func object(parent *jsonorden.Object, key string) *jsonorden.Object {
	value, _ := parent.Get(key)
	child, _ := value.(*jsonorden.Object)
	return child
}

func text(parent *jsonorden.Object, key string) string {
	value, _ := parent.Get(key)
	s, _ := value.(string)
	return s
}

func list(parent *jsonorden.Object, key string) []any {
	value, _ := parent.Get(key)
	items, _ := value.([]any)
	return items
}

func toAny(items []string) []any {
	values := make([]any, len(items))
	for i, item := range items {
		values[i] = item
	}
	return values
}

func isOne(value any) bool {
	switch v := value.(type) {
	case json.Number:
		number, err := v.Float64()
		return err == nil && number == 1
	case bool:
		return v
	}
	return false
}

// str reproduce str() de Python para los valores de un JSON.
func str(value any) string {
	if s, ok := value.(string); ok {
		return s
	}
	return repr(value)
}

// repr reproduce repr() de Python para los valores de un JSON.
func repr(value any) string {
	switch v := value.(type) {
	case nil:
		return "None"
	case bool:
		if v {
			return "True"
		}
		return "False"
	case json.Number:
		if strings.ContainsAny(string(v), ".eE") {
			number, _ := v.Float64()
			return jsonorden.FloatRepr(number)
		}
		return string(v)
	case string:
		return reprString(v)
	case []any:
		items := make([]string, len(v))
		for i, item := range v {
			items[i] = repr(item)
		}
		return "[" + strings.Join(items, ", ") + "]"
	case *jsonorden.Object:
		items := make([]string, 0, v.Len())
		for _, key := range v.Keys() {
			item, _ := v.Get(key)
			items = append(items, reprString(key)+": "+repr(item))
		}
		return "{" + strings.Join(items, ", ") + "}"
	}
	return fmt.Sprint(value)
}

func reprString(s string) string {
	quote := '\''
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	var b strings.Builder
	b.WriteRune(quote)
	for _, r := range s {
		switch {
		case r == quote || r == '\\':
			b.WriteRune('\\')
			b.WriteRune(r)
		case r == '\t':
			b.WriteString(`\t`)
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r < ' ' || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r < 0x7f || unicode.IsPrint(r):
			b.WriteRune(r)
		case r <= 0xff:
			fmt.Fprintf(&b, `\x%02x`, r)
		case r <= 0xffff:
			fmt.Fprintf(&b, `\u%04x`, r)
		default:
			fmt.Fprintf(&b, `\U%08x`, r)
		}
	}
	b.WriteRune(quote)
	return b.String()
}
