package modelo110

// Preparar devuelve una copia de la declaración con los totales calculados como
// calculosPantalla del módulo: 34, 35 y 36 suman las doce filas y la deuda 39 es
// igual al total de retenciones en todos los casos, también en una complementaria.
func Preparar(d Declaracion) Declaracion {
	res := d
	res.Filas = make(map[Concepto]Fila, len(d.Filas))
	for c, f := range d.Filas {
		res.Filas[c] = f
	}
	var t Totales
	for _, c := range conceptos {
		f := d.Filas[c.concepto]
		t.Contribuyentes += f.Contribuyentes
		t.Abonadas += f.Abonadas
		t.Retenciones += f.Retenciones
	}
	t.Deuda = t.Retenciones
	res.Totales = t
	return res
}

// Cuadra indica si los totales declarados coinciden con los que calcula Preparar.
func Cuadra(d Declaracion) bool {
	return Preparar(d).Totales == d.Totales
}
