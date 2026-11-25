package lroeapi

import (
	"encoding/xml"
	"errors"
	"fmt"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func arbolBienesR04(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	folder := filepath.Join(root, lroe.Carpeta, "2026-10-25T010000")
	if err := os.MkdirAll(folder, 0700); err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct{ codigo, raiz string }{{"3.1", "Alta"}, {"3.2", "Mejora"}, {"3.3", "Baja"}, {"3.4", "Regularizacion"}} {
		cab := fmt.Sprintf(`<Cabecera><Modelo>140</Modelo><Capitulo>3</Capitulo><Subcapitulo>%s</Subcapitulo><Operacion>C00</Operacion><Ejercicio>2024</Ejercicio><ObligadoTributario><NIF>%s</NIF></ObligadoTributario></Cabecera>`, item.codigo, ane.NIF)
		contenido := fmt.Sprintf(`<r:LROEPF140Bienes%sConsultaRespuesta xmlns:r="x">%s<ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta></r:LROEPF140Bienes%sConsultaRespuesta>`, item.raiz, cab, item.raiz)
		if item.codigo == "3.1" {
			alta, err := lroe.EscribirAltaBienes(ane, "2024", bienesDePrueba.Bienes)
			if err != nil {
				t.Fatal(err)
			}
			contenido = strings.Replace(string(consultaDeBienesComo(alta)), `xmlns:r="x">`, `xmlns:r="x">`+cab, 1)
		}
		if err := os.WriteFile(filepath.Join(folder, "140-2024-"+item.codigo+"-p1.xml"), []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestActuacionBienConservaOrigenYRechazaRevisionDesfasada(t *testing.T) {
	root := arbolBienesR04(t)
	revision, err := RevisarBienes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	if len(revision.Anotaciones) != 1 {
		t.Fatalf("revisión: %+v", revision)
	}
	b := revision.Anotaciones[0]
	p := ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.1", Operacion: lroe.Modificacion, Clave: b.Clave, Huella: "vieja", Nota: "Factura revisada: afectación parcial", Campos: map[string]string{"PorcentajeAfectacion": "75.00"}}
	if _, _, err := PrepararActuacionBien(root, now, "afectacion", ane, p); !errors.Is(err, ErrOrigenDesfasado) {
		t.Fatalf("desfasada: %v", err)
	}
	p.Huella = b.Huella
	semillas, e, err := PrepararActuacionBien(root, now, "afectacion", ane, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(semillas) != 1 || !semillas[0].SoloPruebas || e.SoloPruebas || e.Motivo != p.Nota || e.Base == "" {
		t.Fatalf("expediente y semilla: %+v %+v", e, semillas)
	}
	xml, err := os.ReadFile(filepath.Join(root, e.Carpeta(), "peticion.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(xml), "<PorcentajeAfectacion>75.00</PorcentajeAfectacion>") || !strings.Contains(string(xml), "<DescripcionAdicional>Portátil</DescripcionAdicional>") {
		t.Fatalf("M00: %s", xml)
	}
	if _, _, err := PrepararActuacionBien(root, now.Add(1000000000), "otra-afectacion", ane, p); err == nil {
		t.Fatal("permitió dos actuaciones simultáneas")
	}
}

func TestMejoraExigeAltaVigenteYPreparaSemillaDelPadre(t *testing.T) {
	root := arbolBienesR04(t)
	p := ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.2", Operacion: lroe.Alta, Nota: "Ampliación de memoria documentada", Campos: map[string]string{"ReferenciaBien": "MEMORIA", "ReferenciaBienOriginal": "NO-EXISTE", "FechaOperacion": "2024-12-01", "Titulo": "P"}}
	if _, _, err := PrepararActuacionBien(root, now, "mejora", ane, p); err == nil {
		t.Fatal("aceptó mejora huérfana")
	}
	p.Campos["ReferenciaBienOriginal"] = "PORTATIL-1"
	semillas, e, err := PrepararActuacionBien(root, now, "mejora", ane, p)
	if err != nil {
		t.Fatal(err)
	}
	if len(semillas) != 1 || semillas[0].Subcapitulo != "3.1" || !semillas[0].SoloPruebas || e.Subcapitulo != "3.2" {
		t.Fatalf("faltan prerrequisitos del ensayo: %+v %+v", semillas, e)
	}
	if _, _, err := PrepararActuacionBien(root, now, "regularizacion", ane, ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.4", Operacion: lroe.Alta, Nota: "Revisión de prorrata", Campos: map[string]string{"ReferenciaBien": "PORTATIL-1", "ProrrataAnoInicio": "20", "ProrrataAnualDefinitiva": "40", "RegularizacionAnualDeduccion": "10.00"}}); err == nil {
		t.Fatal("regularizó un bien no marcado de inversión IVA")
	}
}

func TestPreparacionBienEsIdempotenteYNoAceptaConsultaVaciaDeOtroObligado(t *testing.T) {
	root := arbolBienesR04(t)
	revision, err := RevisarBienes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	b := revision.Anotaciones[0]
	p := ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.1", Operacion: lroe.Modificacion, Clave: b.Clave, Huella: b.Huella, Nota: "Revisión documental", Campos: map[string]string{"PorcentajeAfectacion": "75.00"}}
	s, e, err := PrepararActuacionBien(root, now, "revision", ane, p)
	if err != nil {
		t.Fatal(err)
	}
	s2, e2, err := PrepararActuacionBien(root, now.Add(time.Minute), "revision", ane, p)
	if err != nil {
		t.Fatal(err)
	}
	if s[0].Carpeta() != s2[0].Carpeta() || e.Carpeta() != e2.Carpeta() {
		t.Fatal("repetir preparación duplicó expedientes")
	}
	folder, _ := latest(root)
	ruta := filepath.Join(folder, "140-2024-3.4-p1.xml")
	data, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(ruta, []byte(strings.ReplaceAll(string(data), ane.NIF, "00000000T")), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := PrepararActuacionBien(root, now, "otra", ane, p); err == nil {
		t.Fatal("aceptó consulta vacía de otro obligado")
	}
}

func TestPreflightBienCompruebaOrigenYObligadoDeTodasLasConsultas(t *testing.T) {
	root := arbolBienesR04(t)
	r, err := RevisarBienes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	b := r.Anotaciones[0]
	_, e, err := PrepararActuacionBien(root, now, "afectacion", ane, ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.1", Operacion: lroe.Modificacion, Clave: b.Clave, Huella: b.Huella, Nota: "Revisión documental", Campos: map[string]string{"PorcentajeAfectacion": "75.00"}})
	if err != nil {
		t.Fatal(err)
	}
	folder, _ := latest(root)
	consulta := func(modificar func(string, string) string) Envio {
		return func(_ string, peticion []byte) (Respuesta, error) {
			var p struct {
				Cabecera struct {
					Subcapitulo string
					Ejercicio   string
				}
			}
			if err := xml.Unmarshal(peticion, &p); err != nil {
				return Respuesta{}, err
			}
			data, err := os.ReadFile(filepath.Join(folder, "140-"+p.Cabecera.Ejercicio+"-"+p.Cabecera.Subcapitulo+"-p1.xml"))
			if err != nil {
				return Respuesta{}, err
			}
			contenido := string(data)
			if modificar != nil {
				contenido = modificar(p.Cabecera.Subcapitulo, contenido)
			}
			return Respuesta{Tipo: "Correcto", XML: []byte(contenido)}, nil
		}
	}
	if err := ComprobarVigentes(root, e, consulta(nil)); err != nil {
		t.Fatal(err)
	}
	if err := ComprobarVigentes(root, e, consulta(func(sub, data string) string {
		if sub == "3.1" {
			return strings.Replace(data, "<PorcentajeAfectacion>100.00</PorcentajeAfectacion>", "<PorcentajeAfectacion>50.00</PorcentajeAfectacion>", 1)
		}
		return data
	})); err == nil {
		t.Fatal("no detectó cambio en campo opcional")
	}
	if err := ComprobarVigentes(root, e, consulta(func(sub, data string) string {
		if sub == "3.4" {
			return strings.ReplaceAll(data, ane.NIF, "00000000T")
		}
		return data
	})); err == nil {
		t.Fatal("aceptó consulta vacía de otro obligado")
	}
}

func TestPreparacionBienRecuperaPeticionSinFichaConLaSemillaAcreditada(t *testing.T) {
	root := arbolBienesR04(t)
	r, err := RevisarBienes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	b := r.Anotaciones[0]
	p := ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.1", Operacion: lroe.Modificacion, Clave: b.Clave, Huella: b.Huella, Nota: "Revisión documental", Campos: map[string]string{"PorcentajeAfectacion": "75.00"}}
	semillas, e, err := PrepararActuacionBien(root, now, "recuperable", ane, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, e.Carpeta(), "envio.json")); err != nil {
		t.Fatal(err)
	}
	otra := p
	otra.Nota = "Otra decisión"
	if _, _, err := PrepararActuacionBien(root, now.Add(time.Minute), "recuperable", ane, otra); err == nil {
		t.Fatal("recuperó una petición incompleta con una decisión diferente")
	}
	s2, e2, err := PrepararActuacionBien(root, now.Add(time.Minute), "recuperable", ane, p)
	if err != nil {
		t.Fatal(err)
	}
	if e2.Carpeta() != e.Carpeta() || s2[0].Carpeta() != semillas[0].Carpeta() {
		t.Fatal("duplicó la preparación interrumpida")
	}
	expedientes, err := Expedientes(root)
	if err != nil || len(expedientes) != 2 {
		t.Fatalf("expedientes: %d %v", len(expedientes), err)
	}
}

func TestBienNoAdmiteMejoraMientrasElPadreTieneModificacionPendiente(t *testing.T) {
	root := arbolBienesR04(t)
	r, err := RevisarBienes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	b := r.Anotaciones[0]
	_, _, err = PrepararActuacionBien(root, now, "revisar-padre", ane, ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.1", Operacion: lroe.Modificacion, Clave: b.Clave, Huella: b.Huella, Nota: "Revisión documental", Campos: map[string]string{"PorcentajeAfectacion": "75.00"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := PrepararActuacionBien(root, now.Add(time.Minute), "mejora", ane, ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.2", Operacion: lroe.Alta, Nota: "Ampliación de memoria", Campos: map[string]string{"ReferenciaBien": "MEMORIA", "ReferenciaBienOriginal": "PORTATIL-1", "FechaOperacion": "2024-12-01", "Titulo": "P"}}); err == nil {
		t.Fatal("preparó mejora mientras el alta original tiene una actuación pendiente")
	}
}

func TestBienNoRecuperaOriginalSinUnaFichaQueAcrediteDecision(t *testing.T) {
	root := arbolBienesR04(t)
	p := ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.1", Operacion: lroe.Alta, Nota: "Compra documentada", Campos: map[string]string{"ReferenciaBien": "NUEVO", "FechaOperacion": "2024-12-01", "Titulo": "P", "TipoBien": "I", "DatosBien/Otro/DescripcionAdicional": "Equipo", "Epigrafe": "276300"}}
	_, e, err := PrepararActuacionBien(root, now, "huerfano", ane, p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, e.Carpeta(), "envio.json")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := PrepararActuacionBien(root, now.Add(time.Minute), "huerfano", ane, p); err == nil {
		t.Fatal("reconstruyó un motivo que ningún original acredita")
	}
	carpetas, err := os.ReadDir(filepath.Join(root, CarpetaEnvios))
	if err != nil || len(carpetas) != 1 {
		t.Fatalf("duplicó el original huérfano: %d %v", len(carpetas), err)
	}
}

func TestAnulacionBienNoConfundeAnotacionesDeOtrosEjercicios(t *testing.T) {
	root := arbolBienesR04(t)
	folder, _ := latest(root)
	for _, sub := range []struct{ codigo, raiz string }{{"2.1", "GastosConFactura"}, {"2.2", "GastosSinFactura"}} {
		contenido := fmt.Sprintf(`<r:LROEPF140%sConsultaRespuesta xmlns:r="x"><Cabecera><Modelo>140</Modelo><Capitulo>2</Capitulo><Subcapitulo>%s</Subcapitulo><Operacion>C00</Operacion><Ejercicio>2024</Ejercicio><ObligadoTributario><NIF>%s</NIF></ObligadoTributario></Cabecera><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta></r:LROEPF140%sConsultaRespuesta>`, sub.raiz, sub.codigo, ane.NIF, sub.raiz)
		if err := os.WriteFile(filepath.Join(folder, "140-2024-"+sub.codigo+"-p1.xml"), []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}
	files, err := filepath.Glob(filepath.Join(folder, "140-2024-*.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(strings.Replace(file, "140-2024-", "140-2025-", 1), []byte(strings.ReplaceAll(string(data), "<Ejercicio>2024</Ejercicio>", "<Ejercicio>2025</Ejercicio>")), 0600); err != nil {
			t.Fatal(err)
		}
	}
	rev, err := RevisarBienes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	b := rev.Anotaciones[0]
	_, e, err := PrepararActuacionBien(root, now, "anular", ane, ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.1", Operacion: lroe.Anulacion, Clave: b.Clave, Huella: b.Huella, Nota: "Anotación duplicada documentada"})
	if err != nil {
		t.Fatal(err)
	}
	anioDependencia := "2025"
	consulta := func(_ string, request []byte) (Respuesta, error) {
		var p struct {
			Cabecera struct {
				Ejercicio   string
				Subcapitulo string
			}
		}
		if err := xml.Unmarshal(request, &p); err != nil {
			return Respuesta{}, err
		}
		data, err := os.ReadFile(filepath.Join(folder, "140-"+p.Cabecera.Ejercicio+"-"+p.Cabecera.Subcapitulo+"-p1.xml"))
		if err != nil {
			return Respuesta{}, err
		}
		if p.Cabecera.Ejercicio == anioDependencia && p.Cabecera.Subcapitulo == "3.4" {
			texto := strings.Replace(string(data), "<ExistenRegistros>N</ExistenRegistros>", "<ExistenRegistros>S</ExistenRegistros><Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>1</NumRegistrosTotales></Paginacion>", 1)
			texto = strings.Replace(texto, "</ResultadoConsulta>", `</ResultadoConsulta><BienesRegularizacionAnual><BienRegularizacionAnual><DatosBienRegularizacionAnual><ReferenciaBien>PORTATIL-1</ReferenciaBien><ProrrataAnoInicio>100</ProrrataAnoInicio><ProrrataAnualDefinitiva>80</ProrrataAnualDefinitiva><RegularizacionAnualDeduccion>-10.00</RegularizacionAnualDeduccion></DatosBienRegularizacionAnual><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></BienRegularizacionAnual></BienesRegularizacionAnual>`, 1)
			data = []byte(texto)
		}
		return Respuesta{Tipo: "Correcto", XML: data}, nil
	}
	futuro, futuroErr := consulta("", []byte(`<Peticion><Cabecera><Ejercicio>2025</Ejercicio><Subcapitulo>3.4</Subcapitulo></Cabecera></Peticion>`))
	if futuroErr != nil {
		t.Fatal(futuroErr)
	}
	if err := os.WriteFile(filepath.Join(folder, "140-2025-3.4-p1.xml"), futuro.XML, 0600); err != nil {
		t.Fatal(err)
	}
	if err := ComprobarVigentes(root, e, consulta); err != nil {
		t.Fatalf("una anotación del libro posterior bloquea el ejercicio anterior: %v", err)
	}
	anioDependencia = "2024"
	if err := ComprobarVigentes(root, e, consulta); err == nil || !strings.Contains(err.Error(), "regularización") {
		t.Fatalf("no bloqueó una dependencia nueva del mismo ejercicio: %v", err)
	}

}

func TestEjercicioPosteriorExigeAltaPropiaYPermiteIncorporarElBien(t *testing.T) {
	root := arbolBienesR04(t)
	folder, _ := latest(root)
	files, err := filepath.Glob(filepath.Join(folder, "140-2024-3.*.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		contenido := strings.ReplaceAll(string(data), "<Ejercicio>2024</Ejercicio>", "<Ejercicio>2025</Ejercicio>")
		if strings.Contains(file, "3.1-p1") {
			inicio, fin := strings.Index(contenido, "<BienesAlta>"), strings.Index(contenido, "</BienesAlta>")+len("</BienesAlta>")
			contenido = contenido[:inicio] + contenido[fin:]
			inicio, fin = strings.Index(contenido, "<ResultadoConsulta>"), strings.Index(contenido, "</ResultadoConsulta>")+len("</ResultadoConsulta>")
			contenido = contenido[:inicio] + "<ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta>" + contenido[fin:]
		}
		if err := os.WriteFile(strings.Replace(file, "140-2024-", "140-2025-", 1), []byte(contenido), 0600); err != nil {
			t.Fatal(err)
		}
	}
	rev, err := RevisarBienes(root, "2025")
	if err != nil {
		t.Fatal(err)
	}

	if rev.Referencias["PORTATIL-1"] != "" {
		t.Fatal("ofrece como padre un alta que Hacienda no reconoce en este ejercicio")
	}
	if _, _, err := PrepararActuacionBien(root, now, "regularizacion-2025", ane, ActuacionBien{Ejercicio: "2025", Subcapitulo: "3.4", Operacion: lroe.Alta, Nota: "Revisión anual", Campos: map[string]string{"ReferenciaBien": "PORTATIL-1", "ProrrataAnoInicio": "100", "ProrrataAnualDefinitiva": "80", "RegularizacionAnualDeduccion": "-10.00"}}); err == nil || !strings.Contains(err.Error(), "ejercicio 2025") {
		t.Fatalf("no exige incorporación anual: %v", err)
	}
	semillas, e, err := PrepararActuacionBien(root, now, "incorporar-2025", ane, ActuacionBien{Ejercicio: "2025", Subcapitulo: "3.1", Operacion: lroe.Alta, Nota: "Incorporación anual con amortización revisada", Campos: map[string]string{"ReferenciaBien": "PORTATIL-1", "FechaOperacion": "2024-11-03", "Titulo": "P", "TipoBien": "I", "DatosBien/Otro/DescripcionAdicional": "Portátil", "Epigrafe": "276300", "AmortizacionAcumulada31DiciEjercicioAnt": "200.00"}})
	if err != nil {
		t.Fatal(err)
	}
	if e.Ejercicio != "2025" || len(semillas) != 0 {
		t.Fatal("no creó alta propia en el ejercicio destino")
	}
	data, err := os.ReadFile(filepath.Join(root, e.Carpeta(), "peticion.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "<AmortizacionAcumulada31DiciEjercicioAnt>200.00</AmortizacionAcumulada31DiciEjercicioAnt>") {
		t.Fatal("no conservó la decisión anual documentada")
	}
}

func TestAcuseDeBienDeOtroEjercicioNoAcreditaElEnsayo(t *testing.T) {
	root := arbolBienesR04(t)
	rev, err := RevisarBienes(root, "2024")
	if err != nil {
		t.Fatal(err)
	}
	b := rev.Anotaciones[0]
	_, e, err := PrepararActuacionBien(root, now, "acuse", ane, ActuacionBien{Ejercicio: "2024", Subcapitulo: "3.1", Operacion: lroe.Modificacion, Clave: b.Clave, Huella: b.Huella, Nota: "Revisión documental", Campos: map[string]string{"PorcentajeAfectacion": "75.00"}})
	if err != nil {
		t.Fatal(err)
	}
	acuse := fmt.Sprintf(`<r:LROEPF140BienesAltaModifRespuesta xmlns:r="x"><Cabecera><Modelo>140</Modelo><Capitulo>3</Capitulo><Subcapitulo>3.1</Subcapitulo><Operacion>M00</Operacion><Ejercicio>2025</Ejercicio><ObligadoTributario><NIF>%s</NIF></ObligadoTributario></Cabecera><Registros><Registro><IDBien><ReferenciaBien>PORTATIL-1</ReferenciaBien></IDBien><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Registro></Registros></r:LROEPF140BienesAltaModifRespuesta>`, ane.NIF)
	err = Enviar(root, e, now.Add(time.Minute), func(string, []byte) (Respuesta, error) { return Respuesta{Tipo: "Correcto", XML: []byte(acuse)}, nil }, true)
	if err == nil || len(e.Pruebas.Registros) != 0 {
		t.Fatal("aceptó acuse con referencia correcta pero de otro ejercicio")
	}
}
