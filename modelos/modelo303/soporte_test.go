package modelo303

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/soporteiva"
)

func TestSoporte303ProyectaImportesPorcentajesYMarcas(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat303-sintetico.txt"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerSoporte(b)
	if err != nil {
		t.Fatal(err)
	}
	d, err := DeclaracionDesdeSoporte(doc)
	if err != nil {
		t.Fatal(err)
	}
	if d.Ejercicio != 2026 || d.Periodo != "1M" || d.Declarante.NIF != "00000000T" || d.Casillas["24"].Centimos != 735000 || d.Porcentajes["32"] != 100000 || !d.Marcas["101"] {
		t.Fatalf("proyección BFADAT 303: %+v", d)
	}
	final, err := GenerarSoporte(doc)
	if err != nil || string(final) != string(b) {
		t.Fatalf("BFADAT 303 no conserva bytes: %v", err)
	}
	reconstruido, err := SoporteDesdeDeclaracion(d, "C")
	if err != nil {
		t.Fatal(err)
	}
	reconstruidoBytes, err := GenerarSoporte(reconstruido)
	if err != nil || string(reconstruidoBytes) != string(b) {
		t.Fatalf("declaración 303 no reproduce BFADAT: %v", err)
	}
}

func TestSoporte303ConCuentaReproduceBFADATJava(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat303-domiciliacion.txt"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerSoporte(b)
	if err != nil {
		t.Fatal(err)
	}
	d, err := DeclaracionDesdeSoporte(doc)
	if err != nil {
		t.Fatal(err)
	}
	if d.Pago.IBAN == "" {
		t.Fatal("cuenta RA3 no proyectada")
	}
	construido, err := SoporteDesdeDeclaracion(d, "C")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GenerarSoporte(construido)
	if err != nil || string(got) != string(b) {
		t.Fatalf("BFADAT 303 con RA3 difiere: %v", err)
	}
}

func TestSoporte303ConcursalConservaFechaYTexto185(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat303-concursal.txt"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerSoporte(b)
	if err != nil {
		t.Fatal(err)
	}
	d, err := DeclaracionDesdeSoporte(doc)
	if err != nil {
		t.Fatal(err)
	}
	if d.Fraccionamiento.Desde != "01/01/2026" || d.Textos["185"] != "S" {
		t.Fatalf("fecha o texto concursal 303: %+v", d)
	}
	construido, err := SoporteDesdeDeclaracion(d, "C")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GenerarSoporte(construido)
	if err != nil || string(got) != string(b) {
		t.Fatalf("BFADAT concursal 303 difiere: %v", err)
	}
}

func TestSoporte303RechazaOtroModeloYConservaMarcaExplicita(t *testing.T) {
	ajeno, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat390-sintetico.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerSoporte(ajeno); err == nil {
		t.Fatal("303 aceptó BFADAT 390")
	}
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}, Marcas: map[string]bool{"1": true}}
	doc, err := SoporteDesdeDeclaracion(d, "C")
	if err != nil {
		t.Fatal(err)
	}
	proyectada, err := DeclaracionDesdeSoporte(doc)
	if err != nil || !proyectada.Complementaria {
		t.Fatalf("marca 1 explícita perdida: %v, %+v", err, proyectada)
	}
}

func TestSoporte303RechazaMarcaContradichaPorTexto(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat303-sintetico.txt"))
	if err != nil {
		t.Fatal(err)
	}
	crudo := append(append([]byte(nil), b...), []byte("P00MR0001X\r\n")...)
	if _, err := LeerSoporte(crudo); err == nil {
		t.Fatal("BFADAT aceptó P00TX0001N y P00MR0001X")
	}
}

func TestSoporte303RechazaRegistrosObligatoriosAusentesODuplicados(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat303-domiciliacion.txt"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerSoporte(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, tipo := range []string{"R01", "R05", "R06", "RA3"} {
		for _, duplicado := range []bool{false, true} {
			if tipo == "RA3" && !duplicado {
				continue
			}
			t.Run(tipo+map[bool]string{true: "_duplicado", false: "_ausente"}[duplicado], func(t *testing.T) {
				var linea []byte
				for _, registro := range bytes.Split(b, []byte("\r\n")) {
					if bytes.HasPrefix(registro, []byte(tipo)) {
						linea = append(append([]byte(nil), registro...), '\r', '\n')
						break
					}
				}
				if len(linea) == 0 {
					t.Fatal("fixture sin registro", tipo)
				}
				var crudo []byte
				if duplicado {
					crudo = append(append([]byte(nil), b...), linea...)
				} else {
					crudo = bytes.Replace(b, linea, nil, 1)
				}
				if _, err := LeerSoporte(crudo); err == nil {
					t.Fatal("LeerSoporte aceptó cardinalidad ambigua")
				}
				alterado := doc
				alterado.Registros = append([]RegistroSoporte(nil), doc.Registros...)
				for i, registro := range alterado.Registros {
					if registro.Tipo != tipo {
						continue
					}
					if duplicado {
						alterado.Registros = append(alterado.Registros, registro)
					} else {
						alterado.Registros = append(alterado.Registros[:i], alterado.Registros[i+1:]...)
					}
					break
				}
				if _, err := GenerarSoporte(alterado); err == nil {
					t.Fatal("GenerarSoporte aceptó cardinalidad ambigua")
				}
				if _, err := DeclaracionDesdeSoporte(alterado); err == nil {
					t.Fatal("DeclaracionDesdeSoporte aceptó cardinalidad ambigua")
				}
			})
		}
	}
}

func TestSoporte303ConservaCodigosCanonicosDeCasillasIniciales(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T"}, Casillas: map[string]Importe{
		"03": {Centimos: 10000, Presente: true},
		"04": {Centimos: 400, Presente: true},
	}}
	doc, err := SoporteDesdeDeclaracion(d, "C")
	if err != nil {
		t.Fatal(err)
	}
	data, err := GenerarSoporte(doc)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte("P00IM0003")) || !bytes.Contains(data, []byte("P00IM0004")) {
		t.Fatal("partidas 03/04 ausentes en BFADAT")
	}
	leido, err := LeerSoporte(data)
	if err != nil {
		t.Fatal(err)
	}
	got, err := DeclaracionDesdeSoporte(leido)
	if err != nil {
		t.Fatal(err)
	}
	if got.Casillas["03"].Centimos != 10000 || got.Casillas["04"].Centimos != 400 || got.Casillas["3"].Presente {
		t.Fatalf("casillas tras BFADAT: %+v", got.Casillas)
	}
}

func TestCicloSoporte303ConservaDevolucionCajaYTributacionCero(t *testing.T) {
	preparada, err := Preparar(declaracion303ConDevolucionCajaYTributacionCero())
	if err != nil {
		t.Fatal(err)
	}
	doc, err := SoporteDesdeDeclaracion(preparada, "C")
	if err != nil {
		t.Fatal(err)
	}
	crudo, err := GenerarSoporte(doc)
	if err != nil {
		t.Fatal(err)
	}
	leido, err := LeerSoporte(crudo)
	if err != nil {
		t.Fatal(err)
	}
	proyectada, err := DeclaracionDesdeSoporte(leido)
	if err != nil {
		t.Fatal(err)
	}
	comprobarHechos303Conservados(t, "proyección BFADAT", proyectada)
	repreparada, err := Preparar(proyectada)
	if err != nil {
		t.Fatal(err)
	}
	comprobarHechos303Conservados(t, "preparación tras BFADAT", repreparada)
	if repreparada.TipoResultado != "D" {
		t.Fatalf("tipo de resultado tras BFADAT %q", repreparada.TipoResultado)
	}
	for codigo, valor := range preparada.Casillas {
		if repreparada.Casillas[codigo].Centimos != valor.Centimos {
			t.Fatalf("casilla %s: antes %d, tras BFADAT %d", codigo, valor.Centimos, repreparada.Casillas[codigo].Centimos)
		}
	}
}

func TestSoporte303TruncaElPorcentajeDeImpresionComoJava(t *testing.T) {
	doc, err := soporteiva.DesdeDatos(soporteiva.Datos{Modelo: "303", Ejercicio: 2026, Periodo: "1T", Idioma: "C", NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA", Porcentajes: map[string]int64{"32": 100000, "103": 34567}, Marcas: map[string]bool{"101": true}})
	if err != nil {
		t.Fatal(err)
	}
	d, err := DeclaracionDesdeSoporte(doc)
	if err != nil {
		t.Fatal(err)
	}
	if d.Porcentajes["103"] != 34567 || d.PorcentajeProrrataImpresion != 34 {
		t.Fatalf("103=%d impresión=%d; Java trunca 34,567 a 34", d.Porcentajes["103"], d.PorcentajeProrrataImpresion)
	}
}
