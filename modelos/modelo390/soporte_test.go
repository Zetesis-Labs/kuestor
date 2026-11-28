package modelo390

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/soporteiva"
)

func TestSoporte390ProyectaPartidasFacturasYProrrata(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat390-sintetico.txt"))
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
	if d.Ejercicio != 2025 || d.Periodo != "0A" || d.Declarante.NIF != "00000000T" || d.Casillas["24"].Centimos != 1000 || d.Porcentajes["88"] != 100000 || !d.CriterioCaja || len(d.Facturas.Emitidas) != 1 || len(d.Facturas.Recibidas) != 1 || len(d.Prorratas) != 1 {
		t.Fatalf("proyección BFADAT 390: %+v", d)
	}
	final, err := GenerarSoporte(doc)
	if err != nil || string(final) != string(b) {
		t.Fatalf("BFADAT 390 no conserva bytes: %v", err)
	}
	reconstruido, err := SoporteDesdeDeclaracion(d, "C")
	if err != nil {
		t.Fatal(err)
	}
	reconstruidoBytes, err := GenerarSoporte(reconstruido)
	if err != nil || string(reconstruidoBytes) != string(b) {
		t.Fatalf("declaración 390 no reproduce BFADAT: %v", err)
	}
}

func TestSoporte390ConCuentaReproduceBFADATJava(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat390-domiciliacion.txt"))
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
		t.Fatalf("BFADAT 390 con RA3 difiere: %v", err)
	}
}

func TestSoporte390ConcursalConservaFechaYTextoUno(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat390-concursal.txt"))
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
	if d.Fraccionamiento.Desde != "01/01/2025" || d.Textos["1"] != "S" {
		t.Fatalf("fecha o texto concursal 390: %+v", d)
	}
	construido, err := SoporteDesdeDeclaracion(d, "C")
	if err != nil {
		t.Fatal(err)
	}
	got, err := GenerarSoporte(construido)
	if err != nil || string(got) != string(b) {
		t.Fatalf("BFADAT concursal 390 difiere: %v", err)
	}
}

func TestSoporte390RechazaOtroModeloYConservaMarcaExplicita(t *testing.T) {
	ajeno, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat303-sintetico.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LeerSoporte(ajeno); err == nil {
		t.Fatal("390 aceptó BFADAT 303")
	}
	d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "00000000T"}, Marcas: map[string]bool{"3": true}}
	doc, err := SoporteDesdeDeclaracion(d, "C")
	if err != nil {
		t.Fatal(err)
	}
	proyectada, err := DeclaracionDesdeSoporte(doc)
	if err != nil || !proyectada.CriterioCaja {
		t.Fatalf("marca 3 explícita perdida: %v, %+v", err, proyectada)
	}
}

func TestSoporte390RechazaMarcaContradichaPorTexto(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat390-sintetico.txt"))
	if err != nil {
		t.Fatal(err)
	}
	crudo := append(append([]byte(nil), b...), []byte("P00MR0002X\r\n")...)
	if _, err := LeerSoporte(crudo); err == nil {
		t.Fatal("BFADAT aceptó P00TX0002N y P00MR0002X")
	}
}

func TestSoporte390RechazaRegistrosObligatoriosAusentesODuplicados(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat390-domiciliacion.txt"))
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

func TestSoporte390RechazaSeparadorDecimalInvalido(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat390-sintetico.txt"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := LeerSoporte(b)
	if err != nil {
		t.Fatal(err)
	}
	mutado := false
	for i := range doc.Registros {
		if doc.Registros[i].Tipo == "P00P3" {
			if err := doc.Registros[i].FijarTexto("SEPARADOR", ","); err != nil {
				t.Fatal(err)
			}
			mutado = true
			break
		}
	}
	if !mutado {
		t.Fatal("fixture sin porcentaje P3")
	}
	if _, err := GenerarSoporte(doc); err == nil {
		t.Fatal("se generó porcentaje con separador distinto del oficial")
	}
	if _, err := DeclaracionDesdeSoporte(doc); err == nil {
		t.Fatal("se aceptó porcentaje con separador distinto del oficial")
	}
	crudo := bytes.Replace(b, []byte("P00P30088100.000"), []byte("P00P30088100,000"), 1)
	if bytes.Equal(crudo, b) {
		t.Fatal("fixture sin partida 88")
	}
	if _, err := LeerSoporte(crudo); err == nil {
		t.Fatal("se leyó porcentaje con separador distinto del oficial")
	}
}

func TestCicloSoporte390PreparacionConDevengoImportado(t *testing.T) {
	original, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat390-sintetico.txt"))
	if err != nil {
		t.Fatal(err)
	}
	documento, err := LeerSoporte(original)
	if err != nil {
		t.Fatal(err)
	}
	declaracion, err := DeclaracionDesdeSoporte(documento)
	if err != nil {
		t.Fatal(err)
	}
	cuota := declaracion.Casillas["25"]
	declaracion.DevengoManual = true
	preparado, err := Preparar(declaracion)
	if err != nil {
		t.Fatal(err)
	}
	if preparado.Casillas["25"] != cuota {
		t.Fatal("el modo de devengo importado alteró la cuota")
	}
	if len(preparado.Manuales) != 0 {
		t.Fatal("se inventó procedencia ausente en BFADAT")
	}
	exportado, err := GenerarPresentacion(preparado, "bila-iva.zip", "C", ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "12:00:00", SelloElectronico: "BFA 123456789"})
	if err != nil {
		t.Fatal(err)
	}
	leido, err := LeerPresentacion(exportado.Fichero)
	if err != nil {
		t.Fatal(err)
	}
	if leido.Declaraciones[0].Casillas["25"] != cuota {
		t.Fatal("la presentación perdió la cuota importada")
	}
}

func TestCicloSoporte390ConservaDevolucionCajaSexiesYTributacionCero(t *testing.T) {
	preparada, err := Preparar(declaracion390ConDevolucionCajaSexiesYTributacionCero())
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
	comprobarHechos390Conservados(t, "proyección BFADAT", proyectada)
	repreparada, err := Preparar(proyectada)
	if err != nil {
		t.Fatal(err)
	}
	comprobarHechos390Conservados(t, "preparación tras BFADAT", repreparada)
	if repreparada.TipoResultado != "D" {
		t.Fatalf("tipo de resultado tras BFADAT %q", repreparada.TipoResultado)
	}
	for codigo, valor := range preparada.Casillas {
		if repreparada.Casillas[codigo].Centimos != valor.Centimos {
			t.Fatalf("casilla %s: antes %d, tras BFADAT %d", codigo, valor.Centimos, repreparada.Casillas[codigo].Centimos)
		}
	}
}

func TestSoporte390ConcursalNoConfundeLaMarcaConElTipoDeResultado(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "internal", "soporteiva", "testdata", "bfadat390-concursal.txt"))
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
	if d.TipoResultado != "" || d.Textos["1"] != "S" {
		t.Fatalf("la marca concursal se proyectó como tipo de resultado: tipo=%q texto1=%q", d.TipoResultado, d.Textos["1"])
	}
	preparada, err := Preparar(d)
	if err != nil {
		t.Fatal(err)
	}
	if preparada.TipoResultado != "I" || preparada.Casillas["117"].Centimos != 21000 || preparada.Textos["1"] != "S" {
		t.Fatalf("tipo de resultado tras preparar: tipo=%q 117=%d texto1=%q", preparada.TipoResultado, preparada.Casillas["117"].Centimos, preparada.Textos["1"])
	}
}

func TestSoporte390TruncaElPorcentajeDeImpresionComoJava(t *testing.T) {
	doc, err := soporteiva.DesdeDatos(soporteiva.Datos{Modelo: "390", Ejercicio: 2025, Periodo: "0A", Idioma: "C", NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA", Porcentajes: map[string]int64{"88": 100000, "195": 34567}, Marcas: map[string]bool{"193": true}})
	if err != nil {
		t.Fatal(err)
	}
	d, err := DeclaracionDesdeSoporte(doc)
	if err != nil {
		t.Fatal(err)
	}
	if d.Porcentajes["195"] != 34567 || d.PorcentajeProrrataImpresion != 34 {
		t.Fatalf("195=%d impresión=%d; Java trunca 34,567 a 34", d.Porcentajes["195"], d.PorcentajeProrrataImpresion)
	}
}
