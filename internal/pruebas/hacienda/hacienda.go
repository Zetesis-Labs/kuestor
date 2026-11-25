// Package hacienda simula en memoria el LROE de Batuz: el servicio de consulta y el de presentación, con su mundo real y
// su mundo de pruebas separados, para montar instancias de demostración y probar el producto sin salir a ninguna red.
// Solo guarda y devuelve lo que se le envía; no aplica reglas fiscales.
package hacienda

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

const (
	codigoDuplicado        = "B4_2000003"
	codigoDuplicadoBien    = "B4_2000195"
	codigoInexistente      = "B4_2000004"
	codigoTodosIncorrectos = "B4_1000002"
)

// Simulador es el LROE entero: un mundo real y otro de pruebas, sin estado fuera de la memoria.
type Simulador struct {
	mu         sync.Mutex
	contrasena string
	ahora      func() time.Time
	porPagina  int
	contador   int
	real       *Mundo
	pruebas    *Mundo
}

// Nuevo crea un simulador cuyo certificado se abre con la contraseña dada. Sin reloj usa la hora del sistema.
func Nuevo(contrasena string, ahora func() time.Time) *Simulador {
	if ahora == nil {
		ahora = time.Now
	}
	s := &Simulador{contrasena: contrasena, ahora: ahora, porPagina: 100}
	s.real = &Mundo{sim: s, libros: map[string]*libro{}}
	s.pruebas = &Mundo{sim: s, libros: map[string]*libro{}}
	return s
}

// RegistrosPorPagina fija cuántos registros devuelve cada página de una consulta.
func (s *Simulador) RegistrosPorPagina(n int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.porPagina = max(n, 1)
}

// Real es el mundo al que responden Consulta y Presentacion.
func (s *Simulador) Real() *Mundo { return s.real }

// Pruebas es el mundo al que responden ConsultaPruebas y PresentacionPruebas.
func (s *Simulador) Pruebas() *Mundo { return s.pruebas }

// Conectar tiene la firma de ConectarLROE del servidor: comprueba la contraseña y devuelve el envío del servicio y el
// mundo que corresponden a la dirección. Cualquier otra dirección es un error.
func (s *Simulador) Conectar(dir, contrasena, url string) (lroeapi.Envio, error) {
	var mundo *Mundo
	var consulta bool
	switch url {
	case lroeapi.Consulta:
		mundo, consulta = s.real, true
	case lroeapi.Presentacion:
		mundo = s.real
	case lroeapi.ConsultaPruebas:
		mundo, consulta = s.pruebas, true
	case lroeapi.PresentacionPruebas:
		mundo = s.pruebas
	default:
		return nil, fmt.Errorf("el simulador no atiende %q", url)
	}
	if dir != "" {
		if _, err := os.Stat(filepath.Join(dir, "certificado.p12")); err != nil {
			return nil, fmt.Errorf("no hay certificado guardado: %w", err)
		}
	}
	if contrasena != s.contrasena {
		return nil, errors.New("contraseña incorrecta")
	}
	if consulta {
		return mundo.consultar, nil
	}
	return mundo.presentar, nil
}

type libro struct {
	registros []*registro
}

type registro struct {
	clave     string
	contenido []*nodo
	estado    string
}

// Mundo es el libro de un entorno del LROE, el real o el de pruebas.
type Mundo struct {
	sim    *Simulador
	libros map[string]*libro
}

func claveLibro(nif, subcapitulo, ejercicio string) string {
	return nif + "|" + subcapitulo + "|" + ejercicio
}

func (m *Mundo) libro(nif, subcapitulo, ejercicio string) *libro {
	k := claveLibro(nif, subcapitulo, ejercicio)
	if m.libros[k] == nil {
		m.libros[k] = &libro{}
	}
	return m.libros[k]
}

func (m *Mundo) buscar(nif string, s *subcapitulo, ejercicio, clave string) *registro {
	if s.capitulo == "3" && s.codigo == "3.1" {
		for k, l := range m.libros {
			if !strings.HasPrefix(k, nif+"|"+s.codigo+"|") {
				continue
			}
			for _, r := range l.registros {
				if r.clave == clave {
					return r
				}
			}
		}
		return nil
	}
	for _, r := range m.libro(nif, s.codigo, ejercicio).registros {
		if r.clave == clave {
			return r
		}
	}
	return nil
}

func (s *Simulador) fecha() string { return s.ahora().Format("02-01-2006 15:04:05") }

func (s *Simulador) rechazo(mensaje string) (lroeapi.Respuesta, error) {
	r := lroeapi.Respuesta{Tipo: "Incorrecto", Codigo: "B4_1000001", Mensaje: mensaje}
	return r, fmt.Errorf("el LROE respondió HTTP 400 %s %s", r.Codigo, r.Mensaje)
}

func cabeceraXML(b *bytes.Buffer, s *subcapitulo, operacion, ejercicio, nif, nombre string) {
	fmt.Fprintf(b, "<Cabecera><Modelo>140</Modelo><Capitulo>%s</Capitulo><Subcapitulo>%s</Subcapitulo><Operacion>%s</Operacion><Version>1.0</Version><Ejercicio>%s</Ejercicio>",
		s.capitulo, s.codigo, operacion, ejercicio)
	b.WriteString("<ObligadoTributario>")
	hoja("NIF", nif).escribir(b)
	hoja("ApellidosNombreRazonSocial", nombre).escribir(b)
	b.WriteString("</ObligadoTributario></Cabecera>")
}

func (m *Mundo) consultar(cabecera string, peticion []byte) (lroeapi.Respuesta, error) {
	s := m.sim
	s.mu.Lock()
	defer s.mu.Unlock()
	var datos struct {
		Apa  string `json:"apa"`
		Inte struct {
			NIF string `json:"nif"`
			Nrs string `json:"nrs"`
			Ap1 string `json:"ap1"`
			Ap2 string `json:"ap2"`
		} `json:"inte"`
		Drs struct {
			Mode string `json:"mode"`
			Ejer string `json:"ejer"`
		} `json:"drs"`
	}
	if err := json.Unmarshal([]byte(cabecera), &datos); err != nil {
		return s.rechazo("cabecera ilegible")
	}
	sub := tabla[datos.Apa]
	if sub == nil || datos.Drs.Mode != "140" || datos.Inte.NIF == "" || datos.Drs.Ejer == "" {
		return s.rechazo("consulta sin subcapítulo, obligado o ejercicio")
	}
	raiz, err := leerXML(peticion)
	if err != nil {
		return s.rechazo(err.Error())
	}
	if raiz.valor("Cabecera/Subcapitulo") != sub.codigo {
		return s.rechazo("la petición no es del subcapítulo de la cabecera")
	}
	pagina, err := strconv.Atoi(numeroPagina(raiz))
	if err != nil || pagina < 1 {
		return s.rechazo("número de página inválido")
	}
	nombre := lroe.Obligado{Nombre: datos.Inte.Nrs, Apellido1: datos.Inte.Ap1, Apellido2: datos.Inte.Ap2}.NombreCompleto()
	registros := m.libro(datos.Inte.NIF, sub.codigo, datos.Drs.Ejer).registros
	paginas := (len(registros) + s.porPagina - 1) / s.porPagina
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>`)
	fmt.Fprintf(&b, `<r:%s xmlns:r="%s%s">`, sub.consulta, esquemas, sub.esquemaConsulta)
	cabeceraXML(&b, sub, "C00", datos.Drs.Ejer, datos.Inte.NIF, nombre)
	existen := "N"
	if pagina <= paginas {
		existen = "S"
	}
	fmt.Fprintf(&b, "<ResultadoConsulta><FechaConsulta>%s</FechaConsulta><NumPaginaConsulta>%d</NumPaginaConsulta><ExistenRegistros>%s</ExistenRegistros>", s.fecha(), pagina, existen)
	if existen == "S" {
		mas := "N"
		if pagina < paginas {
			mas = "S"
		}
		fmt.Fprintf(&b, "<Paginacion><NumPaginasTotales>%d</NumPaginasTotales><ExistenMasRegistros>%s</ExistenMasRegistros><NumRegistrosTotales>%d</NumRegistrosTotales></Paginacion>", paginas, mas, len(registros))
	}
	b.WriteString("</ResultadoConsulta>")
	if existen == "S" {
		desde := (pagina - 1) * s.porPagina
		hasta := min(desde+s.porPagina, len(registros))
		fmt.Fprintf(&b, "<%s>", sub.coleccion)
		for _, r := range registros[desde:hasta] {
			escribirRegistro(&b, sub, r)
		}
		fmt.Fprintf(&b, "</%s>", sub.coleccion)
	}
	fmt.Fprintf(&b, "</r:%s>", sub.consulta)
	s.contador++
	return lroeapi.Respuesta{Tipo: "Correcto", Identificativo: fmt.Sprintf("SIM-C-%06d", s.contador), XML: b.Bytes()}, nil
}

func numeroPagina(raiz *nodo) string {
	for _, h := range raiz.hijos {
		if strings.HasPrefix(h.nombre, "Filtro") {
			return h.valor("NumPaginaConsulta")
		}
	}
	return ""
}

func escribirRegistro(b *bytes.Buffer, sub *subcapitulo, r *registro) {
	fmt.Fprintf(b, "<%s>", sub.elemento)
	if sub.datos != "" {
		fmt.Fprintf(b, "<%s>", sub.datos)
	}
	for _, h := range r.contenido {
		h.escribir(b)
	}
	if sub.datos != "" {
		fmt.Fprintf(b, "</%s>", sub.datos)
	}
	fmt.Fprintf(b, "<SituacionRegistro><EstadoRegistro>%s</EstadoRegistro></SituacionRegistro></%s>", r.estado, sub.elemento)
}

type resultado struct {
	id          *nodo
	estado      string
	codigo      string
	descripcion string
}

func (m *Mundo) presentar(_ string, peticion []byte) (lroeapi.Respuesta, error) {
	s := m.sim
	s.mu.Lock()
	defer s.mu.Unlock()
	return m.aplicar(peticion)
}

func (m *Mundo) aplicar(peticion []byte) (lroeapi.Respuesta, error) {
	s := m.sim
	raiz, err := leerXML(peticion)
	if err != nil {
		return s.rechazo(err.Error())
	}
	cab := raiz.hijo("Cabecera")
	sub := tabla[cab.valor("Subcapitulo")]
	operacion, ejercicio, nif := cab.valor("Operacion"), cab.valor("Ejercicio"), cab.valor("ObligadoTributario/NIF")
	if sub == nil || !sub.escribible() || cab.valor("Modelo") != "140" || nif == "" || ejercicio == "" {
		return s.rechazo("petición de escritura sin subcapítulo, obligado o ejercicio")
	}
	anulacion := operacion == lroe.Anulacion
	if !anulacion && operacion != lroe.Alta && operacion != lroe.Modificacion {
		return s.rechazo("operación desconocida " + operacion)
	}
	coleccion := raiz.hijo(sub.coleccion)
	if coleccion == nil || len(coleccion.hijos) == 0 {
		return s.rechazo("petición sin registros")
	}
	libro := m.libro(nif, sub.codigo, ejercicio)
	var resultados []resultado
	correctos := 0
	for _, entrada := range coleccion.hijos {
		extraer := sub.deAlta
		if anulacion {
			extraer = sub.deAnulacion
		}
		clave, id, err := extraer(entrada)
		if err != nil {
			return s.rechazo(err.Error())
		}
		existente := m.buscar(nif, sub, ejercicio, clave)
		vigente := existente != nil && lroe.Reescribible(existente.estado)
		r := resultado{id: id, estado: "Correcto"}
		switch {
		case operacion == lroe.Alta && existente != nil:
			r.estado, r.codigo, r.descripcion = "Incorrecto", codigoDuplicado, "Registro duplicado"
			if sub.capitulo == "3" {
				r.codigo, r.descripcion = codigoDuplicadoBien, "La Referencia del Bien ya existe en el alta, en la mejora de un bien o en una agrupación."
			}
		case operacion == lroe.Alta:
			libro.registros = append(libro.registros, &registro{clave: clave, contenido: entrada.hijos, estado: "Correcto"})
		case !vigente:
			r.estado, r.codigo, r.descripcion = "Incorrecto", codigoInexistente, "El registro no existe en el sistema."
		case operacion == lroe.Modificacion:
			existente.contenido, existente.estado = entrada.hijos, "Correcto"
		default:
			existente.estado = "Anulado"
		}
		if r.estado == "Correcto" {
			correctos++
		}
		resultados = append(resultados, r)
	}
	tipo := "Correcto"
	switch {
	case correctos == 0:
		tipo = "Incorrecto"
	case correctos < len(resultados):
		tipo = "ParcialmenteCorrecto"
	}
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`)
	fmt.Fprintf(&b, `<ns2:%s xmlns:ns2="%s%s.xsd">`, sub.raizAcuse(anulacion), esquemas, sub.raizAcuse(anulacion))
	cabeceraXML(&b, sub, operacion, ejercicio, nif, cab.valor("ObligadoTributario/ApellidosNombreRazonSocial"))
	fmt.Fprintf(&b, "<DatosPresentacion><FechaPresentacion>%s</FechaPresentacion><NIFPresentador>%s</NIFPresentador></DatosPresentacion><Registros>", s.fecha(), nif)
	for _, r := range resultados {
		b.WriteString("<Registro>")
		r.id.escribir(&b)
		fmt.Fprintf(&b, "<SituacionRegistro><EstadoRegistro>%s</EstadoRegistro>", r.estado)
		if r.codigo != "" {
			hoja("CodigoErrorRegistro", r.codigo).escribir(&b)
			hoja("DescripcionErrorRegistroES", r.descripcion).escribir(&b)
		}
		b.WriteString("</SituacionRegistro></Registro>")
	}
	fmt.Fprintf(&b, "</Registros></ns2:%s>", sub.raizAcuse(anulacion))
	s.contador++
	respuesta := lroeapi.Respuesta{Tipo: tipo, Identificativo: fmt.Sprintf("SIM-P-%06d", s.contador), XML: b.Bytes()}
	if tipo == "Incorrecto" {
		respuesta.Codigo, respuesta.Mensaje = codigoTodosIncorrectos, "Todos incorrectos"
	}
	return respuesta, nil
}
