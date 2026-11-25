package hacienda

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

type nodo struct {
	nombre string
	hijos  []*nodo
	texto  string
}

func leerXML(datos []byte) (*nodo, error) {
	decodificador := xml.NewDecoder(bytes.NewReader(datos))
	cima := &nodo{}
	pila := []*nodo{cima}
	var texto strings.Builder
	for {
		ficha, err := decodificador.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("XML inválido: %w", err)
		}
		switch f := ficha.(type) {
		case xml.StartElement:
			hijo := &nodo{nombre: f.Name.Local}
			padre := pila[len(pila)-1]
			padre.hijos = append(padre.hijos, hijo)
			pila = append(pila, hijo)
			texto.Reset()
		case xml.CharData:
			texto.Write(f)
		case xml.EndElement:
			actual := pila[len(pila)-1]
			if len(actual.hijos) == 0 {
				actual.texto = strings.TrimSpace(texto.String())
			}
			pila = pila[:len(pila)-1]
			texto.Reset()
		}
	}
	if len(cima.hijos) != 1 {
		return nil, errors.New("XML sin elemento raíz")
	}
	return cima.hijos[0], nil
}

func (n *nodo) hijo(nombre string) *nodo {
	if n == nil {
		return nil
	}
	for _, h := range n.hijos {
		if h.nombre == nombre {
			return h
		}
	}
	return nil
}

func (n *nodo) camino(ruta string) *nodo {
	for _, parte := range strings.Split(ruta, "/") {
		n = n.hijo(parte)
	}
	return n
}

func (n *nodo) valor(ruta string) string {
	if encontrado := n.camino(ruta); encontrado != nil {
		return encontrado.texto
	}
	return ""
}

func (n *nodo) escribir(b *bytes.Buffer) {
	fmt.Fprintf(b, "<%s>", n.nombre)
	if len(n.hijos) == 0 {
		xml.EscapeText(b, []byte(n.texto))
	}
	for _, h := range n.hijos {
		h.escribir(b)
	}
	fmt.Fprintf(b, "</%s>", n.nombre)
}

func hoja(nombre, texto string) *nodo { return &nodo{nombre: nombre, texto: texto} }

func rama(nombre string, hijos ...*nodo) *nodo {
	var utiles []*nodo
	for _, h := range hijos {
		if h != nil {
			utiles = append(utiles, h)
		}
	}
	return &nodo{nombre: nombre, hijos: utiles}
}

func hojaOpcional(nombre, texto string) *nodo {
	if texto == "" {
		return nil
	}
	return hoja(nombre, texto)
}
