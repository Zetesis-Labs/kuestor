package formatobila

import (
	"strings"
	"testing"
)

func TestEnvolverEscribeLosCamposRCDelModulo(t *testing.T) {
	cuerpo := []byte("<R0>\r\n</R0>")
	salida, err := Envolver(cuerpo, strings.Fields("NENVIO FRECP HRECP FPROC NIFP DISP NOMP EMAILP TELEFONOP IDIOMA"))
	if err != nil {
		t.Fatal(err)
	}
	lineas := strings.Split(string(salida), "\r\n")
	esperado := []string{"<ENVIO>", "<RC>"}
	if lineas[0] != esperado[0] || lineas[1] != esperado[1] || !strings.HasPrefix(lineas[2], "<HASH>") {
		t.Fatalf("cabecera inesperada: %q", lineas[:3])
	}
	if lineas[9] != "<NOMP />" || lineas[10] != "<EMAILP />" || lineas[11] != "<TELEFONOP />" || lineas[12] != "<IDIOMA />" || lineas[13] != "</RC>" {
		t.Fatalf("campos RC inesperados: %q", lineas[3:14])
	}
	if !strings.HasSuffix(string(salida), "</R0>\r\n</ENVIO>") {
		t.Fatalf("cierre inesperado: %q", string(salida))
	}
}

func TestCierreR0LlevaElOrigenDelModulo(t *testing.T) {
	lineas := CierreR0("PL")
	if lineas[1] != "<ORIGEN_DECLARACION>PL</ORIGEN_DECLARACION>" || lineas[3] != "<VERSION_PLATAFORMA>010162</VERSION_PLATAFORMA>" || lineas[4] != "</R0>" {
		t.Fatalf("cierre R0 inesperado: %q", lineas)
	}
}

func TestCMPYBloqueReproducenElFormatoDeLaPlataforma(t *testing.T) {
	f := Campo{Nombre: "NIFD", Imprimible: "S", Tratable: "S"}
	if s := CMP(f, "A&B"); s != "<CMP ID='NIFD' IMP='S' PRC='S'>A&amp;B</CMP>" {
		t.Fatalf("CMP con valor: %q", s)
	}
	if s := CMP(Campo{Nombre: "DISD", Imprimible: " ", Tratable: " "}, ""); s != "<CMP ID='DISD' IMP='N' PRC='N' />" {
		t.Fatalf("CMP vacío: %q", s)
	}
	lineas := Bloque("IMPRESOS", []string{"DOC: A='<'", "PAG:"}, true)
	esperado := []string{"<IMPRESOS>", "<REG NAME='1'>", "<SUBREG ORDEN='1'>DOC: A='&lt;'</SUBREG>", "<SUBREG ORDEN='2'>PAG:</SUBREG>", "</REG>", "</IMPRESOS>"}
	if strings.Join(lineas, "|") != strings.Join(esperado, "|") {
		t.Fatalf("bloque inesperado: %q", lineas)
	}
	if lineas := Bloque("DATOS", []string{"R02 <"}, false); lineas[2] != "<SUBREG ORDEN='1'>R02 <</SUBREG>" {
		t.Fatalf("los registros HOST no se escapan: %q", lineas)
	}
}
