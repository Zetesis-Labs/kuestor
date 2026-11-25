// Package perfilfiscal lee y actualiza decisiones del perfil fiscal sin tocar identidad ni otros datos.
package perfilfiscal

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// Seccion representa una parte editable del perfil y su evidencia.
type Seccion struct {
	Clave        string            `json:"clave"`
	Valores      map[string]string `json:"valores"`
	Desde        string            `json:"desde"`
	Hasta        string            `json:"hasta"`
	Fuente       string            `json:"fuente"`
	ComprobadoEl string            `json:"comprobado_el"`
	Nota         string            `json:"nota"`
}

// Campo describe un dato editable y las opciones sugeridas cuando procede.
type Campo struct {
	Clave    string   `json:"clave"`
	Etiqueta string   `json:"etiqueta"`
	Opciones []string `json:"opciones,omitempty"`
}

// DefinicionSeccion describe los campos editables de una sección.
type DefinicionSeccion struct {
	Clave    string  `json:"clave"`
	Etiqueta string  `json:"etiqueta"`
	Campos   []Campo `json:"campos"`
}

var catalogo = []DefinicionSeccion{
	{"actividad", "Actividad", []Campo{
		{"forma", "Forma", nil}, {"descripcion", "Descripción", nil}, {"fecha_inicio_documentada", "Inicio documentado", nil},
		{"grupo_profesional_iae", "Grupo profesional IAE", nil}, {"epigrafe_declaracion", "Epígrafe de declaración", nil},
		{"identificacion_actividad_declaracion", "Identificación de actividad", nil},
		{"numero_actividades_para_conciliacion", "Número de actividades para conciliación", nil},
		{"cnae_documentado", "CNAE documentado", nil},
	}},
	{"iva", "IVA", []Campo{
		{"administracion", "Administración", nil}, {"regimen_ultimo_documentado", "Último régimen documentado", nil},
		{"periodicidad_ultima_documentada", "Última periodicidad documentada", nil}, {"modelo_periodico", "Modelo periódico", nil},
		{"tributacion_bizkaia_ultima_declaracion_porcentaje", "Tributación en Bizkaia de la última declaración (%)", nil},
	}},
	{"irpf", "IRPF", []Campo{
		{"administracion", "Administración", nil}, {"metodo", "Método", nil}, {"modalidad", "Modalidad", nil},
		{"criterio_temporal_ultimo_declarado", "Último criterio temporal declarado", nil},
	}},
	{"roi", "ROI", []Campo{{"estado_roi", "Situación ROI", []string{"desconocido", "inscrito", "no_inscrito", "solicitado", "baja"}}}},
}

// CatalogoSecciones devuelve las cuatro secciones editables y sus campos.
func CatalogoSecciones() []DefinicionSeccion {
	result := make([]DefinicionSeccion, len(catalogo))
	for i, section := range catalogo {
		result[i] = section
		result[i].Campos = make([]Campo, len(section.Campos))
		copy(result[i].Campos, section.Campos)
		for j := range result[i].Campos {
			result[i].Campos[j].Opciones = append([]string(nil), section.Campos[j].Opciones...)
		}
	}
	return result
}

// Leer proyecta las cuatro secciones editables sin modificar el JSON heredado.
func Leer(original json.RawMessage) ([]Seccion, error) {
	raiz, err := objeto(original)
	if err != nil {
		return nil, fmt.Errorf("perfil fiscal: %w", err)
	}
	result := make([]Seccion, 0, len(catalogo))
	for _, definicion := range catalogo {
		facto, err := objetoOpcional(raiz[definicion.Clave])
		if err != nil {
			return nil, fmt.Errorf("%s: %w", definicion.Clave, err)
		}
		valor, err := objetoOpcional(facto["valor"])
		if err != nil {
			return nil, fmt.Errorf("%s.valor: %w", definicion.Clave, err)
		}
		seccion := Seccion{Clave: definicion.Clave, Valores: map[string]string{}}
		for _, campo := range definicion.Campos {
			if campo.Clave == "estado_roi" {
				seccion.Valores[campo.Clave], err = leerROI(valor)
				if err != nil {
					return nil, fmt.Errorf("%s.estado_roi: %w", definicion.Clave, err)
				}
				continue
			}
			if dato, existe := valor[campo.Clave]; existe && string(dato) != "null" {
				var texto string
				if err := json.Unmarshal(dato, &texto); err == nil {
					seccion.Valores[campo.Clave] = texto
					continue
				}
				if campo.Clave == "numero_actividades_para_conciliacion" {
					var numero json.Number
					if err := json.Unmarshal(dato, &numero); err == nil {
						seccion.Valores[campo.Clave] = numero.String()
						continue
					}
				}
				return nil, fmt.Errorf("%s.%s: tipo de valor no admitido", definicion.Clave, campo.Clave)
			}
		}
		for _, campo := range []struct {
			clave   string
			destino *string
		}{
			{"vigente_desde", &seccion.Desde}, {"vigente_hasta", &seccion.Hasta},
			{"verificado_el", &seccion.ComprobadoEl}, {"nota", &seccion.Nota},
		} {
			*campo.destino, err = cadena(facto[campo.clave])
			if err != nil {
				return nil, fmt.Errorf("%s.%s: %w", definicion.Clave, campo.clave, err)
			}
		}
		var fuentes []string
		if dato := facto["fuentes"]; len(dato) > 0 && string(dato) != "null" {
			if err := json.Unmarshal(dato, &fuentes); err != nil {
				return nil, fmt.Errorf("%s.fuentes: se espera una lista de textos: %w", definicion.Clave, err)
			}
		}
		seccion.Fuente = strings.Join(fuentes, ", ")
		result = append(result, seccion)
	}
	return result, nil
}

// Aplicar actualiza solo las secciones modificadas y conserva los campos desconocidos del perfil.
func Aplicar(original json.RawMessage, secciones []Seccion, hoy string) (json.RawMessage, error) {
	if err := fecha(hoy); err != nil {
		return nil, fmt.Errorf("fecha actual: %w", err)
	}
	if len(secciones) != len(catalogo) {
		return nil, fmt.Errorf("se requieren las cuatro secciones del perfil")
	}
	antes, err := Leer(original)
	if err != nil {
		return nil, err
	}
	raiz, _ := objeto(original)
	recibidas := map[string]Seccion{}
	cambio := false
	for _, seccion := range secciones {
		if _, existe := recibidas[seccion.Clave]; existe {
			return nil, fmt.Errorf("sección %s duplicada", seccion.Clave)
		}
		recibidas[seccion.Clave] = seccion
	}
	for i, definicion := range catalogo {
		nueva, existe := recibidas[definicion.Clave]
		if !existe {
			return nil, fmt.Errorf("falta sección %s", definicion.Clave)
		}
		if reflect.DeepEqual(nueva, antes[i]) {
			continue
		}
		cambio = true
		if err := validar(nueva, definicion, hoy); err != nil {
			return nil, err
		}
		facto, _ := objetoOpcional(raiz[definicion.Clave])
		valor, _ := objetoOpcional(facto["valor"])
		for _, campo := range definicion.Campos {
			texto, existe := nueva.Valores[campo.Clave]
			if !existe {
				continue
			}
			if campo.Clave == "estado_roi" {
				valor["estado_roi"] = codificar(texto)
				switch texto {
				case "inscrito":
					valor["inscrito"] = json.RawMessage("true")
				case "no_inscrito":
					valor["inscrito"] = json.RawMessage("false")
				default:
					valor["inscrito"] = json.RawMessage("null")
				}
			} else if campo.Clave == "numero_actividades_para_conciliacion" {
				numero, _ := strconv.Atoi(texto)
				valor[campo.Clave] = codificar(numero)
			} else {
				valor[campo.Clave] = codificar(texto)
			}
		}
		facto["valor"] = codificar(valor)
		facto["vigente_desde"] = codificar(nueva.Desde)
		if nueva.Hasta == "" {
			delete(facto, "vigente_hasta")
		} else {
			facto["vigente_hasta"] = codificar(nueva.Hasta)
		}
		if nueva.Fuente != antes[i].Fuente {
			facto["fuentes"] = codificar([]string{strings.TrimSpace(nueva.Fuente)})
		}
		facto["verificado_el"] = codificar(nueva.ComprobadoEl)
		facto["nota"] = codificar(nueva.Nota)
		if len(facto["estado"]) == 0 {
			facto["estado"] = codificar("confirmado_por_titular")
		}
		raiz[definicion.Clave] = codificar(facto)
	}
	if !cambio {
		return append(json.RawMessage(nil), original...), nil
	}
	return codificar(raiz), nil
}

func validar(seccion Seccion, definicion DefinicionSeccion, hoy string) error {
	if err := fecha(seccion.Desde); err != nil {
		return fmt.Errorf("%s: fecha de efecto requerida: %w", seccion.Clave, err)
	}
	if seccion.Hasta != "" {
		if err := fecha(seccion.Hasta); err != nil {
			return fmt.Errorf("%s: fecha final: %w", seccion.Clave, err)
		}
		if seccion.Hasta < seccion.Desde {
			return fmt.Errorf("%s: la fecha final precede al inicio", seccion.Clave)
		}
	}
	if err := fecha(seccion.ComprobadoEl); err != nil {
		return fmt.Errorf("%s: fecha de comprobación requerida: %w", seccion.Clave, err)
	}
	if seccion.ComprobadoEl > hoy {
		return fmt.Errorf("%s: comprobación futura", seccion.Clave)
	}
	if strings.TrimSpace(seccion.Fuente) == "" || len(seccion.Fuente) > 500 {
		return fmt.Errorf("%s: fuente requerida de hasta 500 caracteres", seccion.Clave)
	}
	if len(seccion.Nota) > 2000 {
		return fmt.Errorf("%s: nota demasiado larga", seccion.Clave)
	}
	permitidos := map[string]Campo{}
	for _, campo := range definicion.Campos {
		permitidos[campo.Clave] = campo
	}
	for clave, texto := range seccion.Valores {
		campo, existe := permitidos[clave]
		if !existe {
			return fmt.Errorf("%s: campo %s no editable", seccion.Clave, clave)
		}
		if len(texto) > 500 {
			return fmt.Errorf("%s.%s: valor demasiado largo", seccion.Clave, clave)
		}
		if len(campo.Opciones) > 0 && !contiene(campo.Opciones, texto) {
			return fmt.Errorf("%s.%s: valor desconocido", seccion.Clave, clave)
		}
		if clave == "numero_actividades_para_conciliacion" {
			numero, err := strconv.Atoi(texto)
			if err != nil || numero < 1 {
				return fmt.Errorf("%s: número de actividades inválido", seccion.Clave)
			}
		}
		if clave == "fecha_inicio_documentada" && texto != "" {
			if err := fecha(texto); err != nil {
				return fmt.Errorf("%s: fecha de inicio documentada inválida", seccion.Clave)
			}
		}
		if clave == "tributacion_bizkaia_ultima_declaracion_porcentaje" && texto != "" && !porcentaje(texto) {
			return fmt.Errorf("%s: porcentaje inválido", seccion.Clave)
		}
	}
	if seccion.Clave == "roi" && seccion.Valores["estado_roi"] == "" {
		return fmt.Errorf("roi: situación requerida")
	}
	return nil
}

func leerROI(valor map[string]json.RawMessage) (string, error) {
	estado, err := cadena(valor["estado_roi"])
	if err != nil {
		return "", err
	}
	if contiene(catalogo[3].Campos[0].Opciones, estado) {
		return estado, nil
	}
	switch string(valor["inscrito"]) {
	case "true":
		return "inscrito", nil
	case "false":
		return "no_inscrito", nil
	default:
		return "desconocido", nil
	}
}

func objeto(dato json.RawMessage) (map[string]json.RawMessage, error) {
	var valor map[string]json.RawMessage
	if err := json.Unmarshal(dato, &valor); err != nil {
		return nil, err
	}
	if valor == nil {
		return nil, fmt.Errorf("objeto requerido")
	}
	return valor, nil
}

func objetoOpcional(dato json.RawMessage) (map[string]json.RawMessage, error) {
	if len(dato) == 0 {
		return map[string]json.RawMessage{}, nil
	}
	return objeto(dato)
}

func cadena(dato json.RawMessage) (string, error) {
	if len(dato) == 0 || string(dato) == "null" {
		return "", nil
	}
	var valor string
	if err := json.Unmarshal(dato, &valor); err != nil {
		return "", fmt.Errorf("se espera texto: %w", err)
	}
	return valor, nil
}
func codificar(valor any) json.RawMessage { dato, _ := json.Marshal(valor); return dato }
func contiene(valores []string, valor string) bool {
	for _, item := range valores {
		if item == valor {
			return true
		}
	}
	return false
}
func fecha(valor string) error {
	if valor == "" {
		return fmt.Errorf("AAAA-MM-DD")
	}
	f, err := time.Parse(time.DateOnly, valor)
	if err != nil || f.Format(time.DateOnly) != valor {
		return fmt.Errorf("AAAA-MM-DD")
	}
	return nil
}

func porcentaje(valor string) bool {
	partes := strings.Split(valor, ".")
	if len(partes) > 2 || len(partes[0]) == 0 || len(partes[0]) > 3 {
		return false
	}
	if len(partes) == 2 && (len(partes[1]) == 0 || len(partes[1]) > 2) {
		return false
	}
	for _, parte := range partes {
		for _, cifra := range parte {
			if cifra < '0' || cifra > '9' {
				return false
			}
		}
	}
	entero, _ := strconv.Atoi(partes[0])
	return entero < 100 || entero == 100 && (len(partes) == 1 || strings.Trim(partes[1], "0") == "")
}
