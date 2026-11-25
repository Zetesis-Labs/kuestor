package pdf417

import (
	"fmt"
	"image"
	"image/color"
)

// Codificar crea hasta ocho segmentos Macro PDF417 con 19 columnas y nivel ECC 5.
func Codificar(datos []byte) ([]image.Image, error) {
	if len(datos) == 0 {
		return nil, fmt.Errorf("PDF417: contenido vacío")
	}
	const capacidad = 840
	n := (len(datos) + capacidad - 1) / capacidad
	if n > 8 {
		return nil, fmt.Errorf("PDF417: el contenido necesita más de ocho segmentos")
	}
	var salida []image.Image
	for i := 0; i < n; i++ {
		parte := datos[i*capacidad : min((i+1)*capacidad, len(datos))]
		palabras := compactar(parte)
		macro := []int{928, (100000 + i) / 900, (100000 + i) % 900, 1, 0, 1}
		if i == n-1 {
			macro = append(macro, 922)
		}
		filas := (1 + len(palabras) + len(macro) + 64 + 18) / 19
		for len(palabras)+len(macro)+65 < filas*19 {
			palabras = append(palabras, 900)
		}
		palabras = append(palabras, macro...)
		palabras = append([]int{len(palabras) + 1}, palabras...)
		palabras = append(palabras, corregir(palabras)...)
		salida = append(salida, dibujar(palabras, filas))
	}
	return salida, nil
}

func compactar(datos []byte) []int {
	modo := 901
	if len(datos)%6 == 0 {
		modo = 924
	}
	out := []int{modo}
	for len(datos) >= 6 {
		var numero uint64
		for _, b := range datos[:6] {
			numero = numero<<8 | uint64(b)
		}
		var grupo [5]int
		for i := 4; i >= 0; i-- {
			grupo[i] = int(numero % 900)
			numero /= 900
		}
		out = append(out, grupo[:]...)
		datos = datos[6:]
	}
	for _, b := range datos {
		out = append(out, int(b))
	}
	return out
}

func corregir(datos []int) []int {
	factores := []int{1}
	raiz := 1
	for i := 1; i <= 64; i++ {
		raiz = raiz * 3 % 929
		nuevo := make([]int, len(factores)+1)
		for j, v := range factores {
			nuevo[j] = (nuevo[j] + 929 - v*raiz%929) % 929
			nuevo[j+1] = (nuevo[j+1] + v) % 929
		}
		factores = nuevo
	}
	ecc := make([]int, 64)
	for _, palabra := range datos {
		t := (palabra + ecc[63]) % 929
		for j := 63; j > 0; j-- {
			ecc[j] = (ecc[j-1] + 929 - t*factores[j]%929) % 929
		}
		ecc[0] = (929 - t*factores[0]%929) % 929
	}
	out := make([]int, 64)
	for i, v := range ecc {
		out[63-i] = (929 - v) % 929
	}
	return out
}

func dibujar(palabras []int, filas int) image.Image {
	const margen, escala, alto = 4, 3, 9
	const ancho = (19+4)*17 + 1
	imagen := image.NewGray(image.Rect(0, 0, (ancho+2*margen)*escala, filas*alto+2*margen*escala))
	for i := range imagen.Pix {
		imagen.Pix[i] = 255
	}
	for fila := 0; fila < filas; fila++ {
		indicadores := [3]int{(filas - 1) / 3, 15 + (filas-1)%3, 18}
		grupo := fila % 3
		patron := []int{inicio, patrones[grupo][30*(fila/3)+indicadores[grupo]]}
		for _, v := range palabras[fila*19 : (fila+1)*19] {
			patron = append(patron, patrones[grupo][v])
		}
		patron = append(patron, patrones[grupo][30*(fila/3)+indicadores[(grupo+2)%3]], fin)
		x := margen * escala
		for i, p := range patron {
			bits := 17
			if i == len(patron)-1 {
				bits = 18
			}
			for b := bits - 1; b >= 0; b-- {
				if p&(1<<b) != 0 {
					for dx := 0; dx < escala; dx++ {
						for dy := 0; dy < alto; dy++ {
							imagen.SetGray(x+dx, margen*escala+fila*alto+dy, color.Gray{Y: 0})
						}
					}
				}
				x += escala
			}
		}
	}
	return imagen
}
