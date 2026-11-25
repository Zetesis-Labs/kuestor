package modelo303

import "testing"

func TestPrepararRechazaEntradasQueCambiarianSuSignificado303(t *testing.T) {
	for nombre, entrada := range map[string]Declaracion{
		"importe ausente con valor": {Casillas: map[string]Importe{"07": {Centimos: 10000}}},
		"casilla desconocida":       {Casillas: map[string]Importe{"999": {Centimos: 10000, Presente: true}}},
		"porcentaje como importe":   {Casillas: map[string]Importe{"32": {Centimos: 10000, Presente: true}}},
		"importe como porcentaje":   {Porcentajes: map[string]Milesimas{"07": 21000}},
		"marca desconocida":         {Marcas: map[string]bool{"999": true}},
		"texto desconocido":         {Textos: map[string]string{"999": "importe"}},
	} {
		t.Run(nombre, func(t *testing.T) {
			if _, err := Preparar(entrada); err == nil {
				t.Fatal("acepta una entrada que no representa una casilla del modelo")
			}
		})
	}
}

func TestPrepararAislaLosTextosDelBorrador303(t *testing.T) {
	entrada := Declaracion{Textos: map[string]string{"185": "X"}}
	preparada, err := Preparar(entrada)
	if err != nil {
		t.Fatal(err)
	}
	preparada.Textos["185"] = "S"
	if entrada.Textos["185"] != "X" {
		t.Fatal("editar la declaración preparada modifica el borrador original")
	}
}
