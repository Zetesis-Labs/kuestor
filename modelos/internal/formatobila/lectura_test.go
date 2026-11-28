package formatobila

import (
	"strings"
	"testing"
)

func TestProtegerHostEscapaSoloRegistrosHOSTYConservaCRLF(t *testing.T) {
	entrada := []byte("<R0>\r\n<CMP ID='X'>A&amp;B</CMP>\r\n<DATOS>\r\n<SUBREG ORDEN='1'>A&B<C>\xd1</SUBREG>\r\n</DATOS>\r\n<IMPRESOS>\r\n<SUBREG ORDEN='1'>A&amp;B</SUBREG>\r\n</IMPRESOS>\r\n")
	esperado := "<R0>\r\n<CMP ID='X'>A&amp;B</CMP>\r\n<DATOS>\r\n<SUBREG ORDEN='1'>A&amp;B&lt;C&gt;Ñ</SUBREG>\r\n</DATOS>\r\n<IMPRESOS>\r\n<SUBREG ORDEN='1'>A&amp;B</SUBREG>\r\n</IMPRESOS>\r\n"
	salida, err := protegerHost(entrada)
	if err != nil || string(salida) != esperado {
		t.Fatalf("protegerHost = %q, %v", salida, err)
	}
	if _, err := protegerHost([]byte("<DATOS>\r\n<SUBREG ORDEN='1'>sin cierre\r\n</DATOS>")); err == nil {
		t.Fatal("aceptó un registro HOST incompleto")
	}
}

func TestLeerHostRecuperaLoQueEscribeHostCampo(t *testing.T) {
	campos := []Campo{
		{Nombre: "TIPO", Longitud: 1, Objeto: "Otros", Propiedad: "TIPO", Tipo: "TXT", Registro: "R"},
		{Nombre: "RELLENO", Longitud: 3, Tipo: "TXT", Registro: "R"},
		{Nombre: "NUM", Longitud: 4, Objeto: "T", Propiedad: "NUM", Tipo: "NE+", Registro: "R"},
		{Nombre: "VAL", Longitud: 12, Objeto: "T", Propiedad: "VAL", Tipo: "NE+-", Registro: "R"},
		{Nombre: "RES", Longitud: 11, Objeto: "Otros", Propiedad: "RES", Tipo: "NNE+", Registro: "R"},
		{Nombre: "SIGNO", Longitud: 12, Objeto: "Otros", Propiedad: "SIGNO", Tipo: "NNE+-", Registro: "R"},
		{Nombre: "OTRO", Longitud: 5, Objeto: "Otros", Propiedad: "OTRO", Tipo: "TXT", Registro: "X"},
		{Nombre: "CP", Longitud: 5, Objeto: "Otros", Propiedad: "CP", Tipo: "NUM", Registro: "R"},
	}
	v := map[string]string{"Otros.TIPO": "D", "T.NUM": "7", "T.VAL": "-4500", "Otros.RES": "45000", "Otros.SIGNO": "+00000021000", "Otros.CP": "48001"}
	var registro strings.Builder
	for _, f := range campos {
		if f.Registro != "R" {
			continue
		}
		s, err := HostCampo(f, v)
		if err != nil {
			t.Fatal(err)
		}
		if len([]rune(s)) != AnchoHost(f) {
			t.Fatalf("%s ocupa %d posiciones y AnchoHost dice %d", f.Nombre, len([]rune(s)), AnchoHost(f))
		}
		registro.WriteString(s)
	}
	leidos, err := LeerHost(registro.String(), campos, "R")
	if err != nil {
		t.Fatal(err)
	}
	esperado := map[string]string{"Otros.TIPO": "D", "T.NUM": "*@+0007#", "T.VAL": "*@-00000004500#", "Otros.RES": "*&+00000045000#", "Otros.SIGNO": "*&+00000021000#", "Otros.CP": "48001"}
	for k, x := range esperado {
		if leidos[k] != x {
			t.Errorf("%s = %q, esperaba %q", k, leidos[k], x)
		}
	}
	if _, ok := leidos["Otros.OTRO"]; ok || len(leidos) != len(esperado) {
		t.Fatalf("leyó campos de otro registro o de relleno: %v", leidos)
	}
	if _, err := LeerHost(registro.String()+" ", campos, "R"); err == nil {
		t.Fatal("aceptó un registro con posiciones de más")
	}
	if _, err := LeerHost(registro.String()[:10], campos, "R"); err == nil {
		t.Fatal("aceptó un registro truncado")
	}
}
