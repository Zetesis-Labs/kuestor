package lroeapi

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func consultaDePeticion(peticion []byte) []byte {
	s := string(peticion)
	inicio, fin := strings.Index(s, "<Cabecera>"), strings.Index(s, "</Cabecera>")
	cabecera := s[inicio : fin+len("</Cabecera>")]
	cabecera = strings.ReplaceAll(cabecera, "<Operacion>M00</Operacion>", "<Operacion>C00</Operacion>")
	cabecera = strings.ReplaceAll(cabecera, "<Operacion>A00</Operacion>", "<Operacion>C00</Operacion>")
	return []byte(strings.Replace(string(comoConsulta(peticion)), "<ResultadoConsulta>", cabecera+"<ResultadoConsulta>", 1))
}

func expedienteSinRespuesta21(t *testing.T) (string, *Expediente, []byte) {
	t.Helper()
	root := arbolConConsulta(t)
	e, err := PrepararGastos(root, now, "incierto", ane, ajustesDePrueba, lroe.Modificacion)
	if err != nil {
		t.Fatal(err)
	}
	peticion, err := os.ReadFile(filepath.Join(root, e.Carpeta(), peticionFile))
	if err != nil {
		t.Fatal(err)
	}
	consulta := consultaDePeticion(peticion)
	if err := Enviar(root, e, now, servicio(t, lroe.Modificacion, respuestaCorrecta(lroe.Modificacion)), true); err != nil {
		t.Fatal(err)
	}
	if err := VerificarEnPruebas(root, e, now, consultaQueDevuelve(consulta)); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, e, now.Add(time.Minute), func(string, []byte) (Respuesta, error) { return Respuesta{}, ErrSinRespuesta }, false); !errors.Is(err, ErrSinRespuesta) {
		t.Fatalf("no se reprodujo la pérdida de respuesta: %v", err)
	}
	return root, e, consulta
}

func TestConciliarConfirmaLoConsultadoSinInventarAcuseNiPermitirReenvio(t *testing.T) {
	root, e, consulta := expedienteSinRespuesta21(t)
	folder := filepath.Join(root, e.Carpeta())
	antes := map[string]string{}
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range entries {
		data, err := os.ReadFile(filepath.Join(folder, f.Name()))
		if err != nil {
			t.Fatal(err)
		}
		antes[f.Name()] = archivos.DigestBytes(data)
	}
	consultas := 0
	consultar := func(cabecera string, peticion []byte) (Respuesta, error) {
		consultas++
		if !strings.Contains(string(peticion), "<Operacion>C00</Operacion>") || !strings.Contains(cabecera, `"apa":"2.1"`) {
			t.Fatal("la conciliación no se limitó a consultar el subcapítulo")
		}
		return Respuesta{Tipo: "Correcto", XML: consulta}, nil
	}
	if err := Reconciliar(root, e, now.Add(2*time.Minute), consultar, Consulta); err != nil {
		t.Fatal(err)
	}
	e, err = LeerExpediente(root, e.Carpeta())
	if err != nil {
		t.Fatal(err)
	}
	if consultas != 1 || e.Estado != "confirmado_por_consulta" || e.Real.Tipo != tipoSinRespuesta || e.Real.Presentacion.Fecha != "" || e.Real.Respuesta != "" || len(e.Real.Registros) != 0 {
		t.Fatalf("la consulta no debe convertirse en acuse: %+v", e)
	}
	if e.Conciliacion == nil || e.Conciliacion.Resultado != "coincide" || len(e.Conciliacion.Consultas) != 1 || len(e.Conciliaciones) != 1 {
		t.Fatalf("falta evidencia conservada: %+v", e.Conciliacion)
	}
	for name, digest := range antes {
		data, err := os.ReadFile(filepath.Join(folder, name))
		if err != nil || archivos.DigestBytes(data) != digest {
			t.Fatalf("se modificó un hecho previo: %s %v", name, err)
		}
	}
	if err := Enviar(root, e, now.Add(3*time.Minute), func(string, []byte) (Respuesta, error) { t.Fatal("se reenvió el expediente"); return Respuesta{}, nil }, false); err == nil {
		t.Fatal("la confirmación no debe desbloquear un segundo envío")
	}
}

func TestConciliarConservaConsultasSucesivasYUnaDiscrepanciaNoQuedaConfirmada(t *testing.T) {
	root, e, consulta := expedienteSinRespuesta21(t)
	momento := now.Add(2 * time.Minute)
	if err := Reconciliar(root, e, momento, consultaQueDevuelve(consulta), Consulta); err != nil {
		t.Fatal(err)
	}
	cambiada := []byte(strings.Replace(string(consulta), "<CuotaIVADeducible>10.13</CuotaIVADeducible>", "<CuotaIVADeducible>10.61</CuotaIVADeducible>", 1))
	if err := Reconciliar(root, e, momento.Add(time.Nanosecond), consultaQueDevuelve(cambiada), Consulta); err != nil {
		t.Fatal(err)
	}
	releido, err := LeerExpediente(root, e.Carpeta())
	if err != nil || releido.Estado != "sin_respuesta" || len(releido.Conciliaciones) != 2 || releido.Conciliaciones[0].Resultado != "coincide" || releido.Conciliacion.Resultado != "difiere" || len(releido.Conciliacion.Discrepancias) != 1 {
		t.Fatalf("última consulta distinta conservando historial: %+v %v", releido, err)
	}
	if releido.Conciliacion.Registros[0].Estado != "difiere" || releido.Conciliacion.Registros[1].Estado != "coincide" {
		t.Fatalf("el resultado debe distinguir cada registro: %+v", releido.Conciliacion.Registros)
	}
}

func TestConciliarNoConfirmaUnaConsultaAjenaIncompletaODuplicada(t *testing.T) {
	casos := []struct {
		nombre  string
		alterar func([]byte) []byte
	}{
		{"otro obligado", func(x []byte) []byte {
			return []byte(strings.Replace(string(x), "<NIF>"+ane.NIF+"</NIF>", "<NIF>00000000T</NIF>", 1))
		}},
		{"otro ejercicio", func(x []byte) []byte {
			return []byte(strings.Replace(string(x), "<Ejercicio>2024</Ejercicio>", "<Ejercicio>2025</Ejercicio>", 1))
		}},
		{"otra página", func(x []byte) []byte {
			return []byte(strings.Replace(string(x), "<NumPaginaConsulta>1</NumPaginaConsulta>", "<NumPaginaConsulta>2</NumPaginaConsulta>", 1))
		}},
		{"paginación incompleta", func(x []byte) []byte {
			return []byte(strings.Replace(string(x), "<NumPaginasTotales>1</NumPaginasTotales>", "<NumPaginasTotales>2</NumPaginasTotales>", 1))
		}},
		{"anotación duplicada", func(x []byte) []byte {
			s := string(x)
			inicio, fin := strings.Index(s, "<Gasto>"), strings.Index(s, "</Gasto>")+len("</Gasto>")
			return []byte(strings.Replace(s, "</Gastos>", s[inicio:fin]+"</Gastos>", 1))
		}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			root, e, consulta := expedienteSinRespuesta21(t)
			if err := Reconciliar(root, e, now.Add(2*time.Minute), consultaQueDevuelve(caso.alterar(consulta)), Consulta); err == nil {
				t.Fatal("una consulta que no acredita el libro solicitado se aceptó")
			}
			releido, err := LeerExpediente(root, e.Carpeta())
			if err != nil || releido.Estado != "sin_respuesta" || releido.Conciliacion != nil {
				t.Fatalf("se confirmó una consulta inválida: %+v %v", releido, err)
			}
		})
	}
}

func TestConciliarNoConfirmaAusenciasNiRegistrosAceptadosConErrores(t *testing.T) {
	for _, estado := range []string{"AceptadoConErrores", "Anulado", "ausente"} {
		t.Run(estado, func(t *testing.T) {
			root, e, consulta := expedienteSinRespuesta21(t)
			s := strings.ReplaceAll(string(consulta), "<EstadoRegistro>Correcto</EstadoRegistro>", "<EstadoRegistro>"+estado+"</EstadoRegistro>")
			if estado == "ausente" {
				inicio, fin := strings.Index(s, "<Gastos>"), strings.Index(s, "</Gastos>")+len("</Gastos>")
				s = s[:inicio] + "<Gastos/>" + s[fin:]
				s = strings.Replace(s, "<ExistenRegistros>S</ExistenRegistros>", "<ExistenRegistros>N</ExistenRegistros>", 1)
			}
			if err := Reconciliar(root, e, now.Add(2*time.Minute), consultaQueDevuelve([]byte(s)), Consulta); err != nil {
				t.Fatal(err)
			}
			if e.Estado != "sin_respuesta" || e.Conciliacion.Resultado != "difiere" || len(e.Conciliacion.Discrepancias) != 2 {
				t.Fatalf("se dio por confirmado lo que no está Correcto: %+v", e)
			}
		})
	}
}

func TestConciliarNoPierdeElResultadoPrevioSiFallaLaConsulta(t *testing.T) {
	root, e, consulta := expedienteSinRespuesta21(t)
	if err := Reconciliar(root, e, now.Add(2*time.Minute), consultaQueDevuelve(consulta), Consulta); err != nil {
		t.Fatal(err)
	}
	if err := Reconciliar(root, e, now.Add(3*time.Minute), func(string, []byte) (Respuesta, error) { return Respuesta{}, ErrSinRespuesta }, Consulta); !errors.Is(err, ErrSinRespuesta) {
		t.Fatalf("el fallo de consulta debe propagarse: %v", err)
	}
	releido, err := LeerExpediente(root, e.Carpeta())
	if err != nil || releido.Estado != "confirmado_por_consulta" || len(releido.Conciliaciones) != 1 {
		t.Fatalf("se perdió la evidencia anterior o se inventó otra: %+v %v", releido, err)
	}
}

func TestConciliarRechazaLaPeticionAlteradaYElEntornoEquivocadoAntesDeConsultar(t *testing.T) {
	for _, caso := range []string{"huella", "entorno"} {
		t.Run(caso, func(t *testing.T) {
			root, e, _ := expedienteSinRespuesta21(t)
			servicio := Consulta
			if caso == "huella" {
				if err := os.WriteFile(filepath.Join(root, e.Carpeta(), peticionFile), []byte("alterada"), 0600); err != nil {
					t.Fatal(err)
				}
			} else {
				servicio = ConsultaPruebas
			}
			if err := Reconciliar(root, e, now.Add(2*time.Minute), func(string, []byte) (Respuesta, error) {
				t.Fatal("se consultó con petición alterada o entorno ajeno")
				return Respuesta{}, nil
			}, servicio); err == nil {
				t.Fatal("no se rechazó la conciliación insegura")
			}
		})
	}
}

func TestConciliarCompletaVariasPaginasYRechazaEvidenciaAlteradaAlReabrir(t *testing.T) {
	root, e, consulta := expedienteSinRespuesta21(t)
	s := string(consulta)
	principio := strings.Index(s, "<Gasto>")
	separacion := strings.Index(s, "</Gasto>") + len("</Gasto>")
	final := strings.Index(s, "</Gastos>")
	paginas := []string{s[:separacion] + s[final:], s[:principio] + s[separacion:]}
	for i := range paginas {
		paginas[i] = strings.Replace(paginas[i], "<NumPaginasTotales>1", "<NumPaginasTotales>2", 1)
	}
	paginas[0] = strings.Replace(paginas[0], "<ExistenMasRegistros>N", "<ExistenMasRegistros>S", 1)
	paginas[1] = strings.Replace(paginas[1], "<NumPaginaConsulta>1", "<NumPaginaConsulta>2", 1)
	llamadas := 0
	err := Reconciliar(root, e, now.Add(2*time.Minute), func(_ string, peticion []byte) (Respuesta, error) {
		llamadas++
		if llamadas > len(paginas) {
			t.Fatal("consulta de más páginas de las anunciadas")
		}
		if !strings.Contains(string(peticion), fmt.Sprintf("<NumPaginaConsulta>%d</NumPaginaConsulta>", llamadas)) {
			t.Fatalf("página incorrecta: %s", peticion)
		}
		return Respuesta{Tipo: "Correcto", XML: []byte(paginas[llamadas-1])}, nil
	}, Consulta)
	if err != nil {
		t.Fatal(err)
	}
	if llamadas != 2 || e.Estado != "confirmado_por_consulta" || len(e.Conciliacion.Consultas) != 2 {
		t.Fatalf("consulta incompleta: %+v", e)
	}
	nombre := filepath.Join(root, e.Carpeta(), e.Conciliacion.Consultas[1])
	if err := os.WriteFile(nombre, []byte("consulta alterada"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LeerExpediente(root, e.Carpeta()); err == nil {
		t.Fatal("se aceptó una evidencia de consulta alterada")
	}
}

func TestConciliarUnEnvioInterrumpidoSinHechoDeRespuesta(t *testing.T) {
	root, e, consulta := expedienteSinRespuesta21(t)
	nombre := now.Add(time.Minute).Format(sello) + "-real.json"
	if err := os.Remove(filepath.Join(root, e.Carpeta(), nombre)); err != nil {
		t.Fatal(err)
	}
	if err := Reconciliar(root, e, now.Add(2*time.Minute), consultaQueDevuelve(consulta), Consulta); err != nil {
		t.Fatal(err)
	}
	releido, err := LeerExpediente(root, e.Carpeta())
	if err != nil || releido.Real.Tipo != tipoSinRespuesta || releido.Estado != "confirmado_por_consulta" {
		t.Fatalf("inicio sin respuesta: %+v %v", releido, err)
	}
}

func TestConciliarAltasModificacionesYAnulacionesDeGastosSinFactura(t *testing.T) {
	for _, operacion := range []string{lroe.Alta, lroe.Modificacion, lroe.Anulacion} {
		t.Run(operacion, func(t *testing.T) {
			root := arbolConConsulta(t)
			e, err := Preparar(root, now, "incierto-reta", ane, "2026", operacion, []lroe.GastoSinFactura{reta("2026-01-31")}, nil)
			if err != nil {
				t.Fatal(err)
			}
			if err := Enviar(root, e, now, correcto, true); err != nil {
				t.Fatal(err)
			}
			if err := Enviar(root, e, now.Add(time.Minute), func(string, []byte) (Respuesta, error) { return Respuesta{}, ErrSinRespuesta }, false); !errors.Is(err, ErrSinRespuesta) {
				t.Fatal(err)
			}
			estado := "Correcto"
			if operacion == lroe.Anulacion {
				estado = "Anulado"
			}
			consulta := []byte(fmt.Sprintf(`<LROEPF140GastosSinFacturaConsultaRespuesta><Cabecera><Modelo>140</Modelo><Capitulo>2</Capitulo><Subcapitulo>2.2</Subcapitulo><Ejercicio>2026</Ejercicio><Operacion>C00</Operacion><ObligadoTributario><NIF>%s</NIF></ObligadoTributario></Cabecera><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>S</ExistenRegistros><Paginacion><NumPaginasTotales>1</NumPaginasTotales><ExistenMasRegistros>N</ExistenMasRegistros><NumRegistrosTotales>1</NumRegistrosTotales></Paginacion></ResultadoConsulta><Gastos><Gasto><DatosGasto><FechaOperacion>31-01-2026</FechaOperacion><Renta><Epigrafe>276300</Epigrafe><Concepto>64201</Concepto><Linea>1</Linea><ImporteGastoIRPF>431.37</ImporteGastoIRPF></Renta></DatosGasto><SituacionRegistro><EstadoRegistro>%s</EstadoRegistro></SituacionRegistro></Gasto></Gastos></LROEPF140GastosSinFacturaConsultaRespuesta>`, ane.NIF, estado))
			if err := Reconciliar(root, e, now.Add(2*time.Minute), consultaQueDevuelve(consulta), Consulta); err != nil {
				t.Fatal(err)
			}
			if e.Estado != "confirmado_por_consulta" || len(e.Conciliacion.Registros) != 1 || e.Conciliacion.Registros[0].Estado != "coincide" {
				t.Fatalf("no se confirmó %s: %+v", operacion, e)
			}
		})
	}
}

func TestConciliarRechazaUnaConsultaQueNiegaLosRegistrosQueContiene(t *testing.T) {
	for _, subcapitulo := range []string{"2.1", "3.1"} {
		t.Run(subcapitulo, func(t *testing.T) {
			var root string
			var e *Expediente
			var consulta []byte
			if subcapitulo == "2.1" {
				root, e, consulta = expedienteSinRespuesta21(t)
			} else {
				root = arbolConConsulta(t)
				if err := os.WriteFile(filepath.Join(root, consultaGuardada, "140-2024-3.1-p1.xml"), empty(lroe.Peticion(ane, lroe.BienesAlta, "2024", 1)), 0600); err != nil {
					t.Fatal(err)
				}
				var err error
				e, err = PrepararBienes(root, now, "bien-incierto", ane, bienesDePrueba)
				if err != nil {
					t.Fatal(err)
				}
				peticion, err := os.ReadFile(filepath.Join(root, e.Carpeta(), peticionFile))
				if err != nil {
					t.Fatal(err)
				}
				s := string(peticion)
				cabecera := s[strings.Index(s, "<Cabecera>") : strings.Index(s, "</Cabecera>")+len("</Cabecera>")]
				cabeceraConsulta := strings.Replace(cabecera, "<Operacion>A00</Operacion>", "<Operacion>C00</Operacion>", 1)
				consulta = []byte(strings.Replace(string(consultaDeBienesComo(peticion)), "<ResultadoConsulta>", cabeceraConsulta+"<ResultadoConsulta>", 1))
				respuesta := []byte(`<LROEPF140BienesAltaModifRespuesta>` + cabecera + `<Registros><Registro><IDBien><ReferenciaBien>PORTATIL-1</ReferenciaBien></IDBien><SituacionRegistro><EstadoRegistro>Correcto</EstadoRegistro></SituacionRegistro></Registro></Registros></LROEPF140BienesAltaModifRespuesta>`)
				if err := Enviar(root, e, now, consultaQueDevuelve(respuesta), true); err != nil {
					t.Fatal(err)
				}
				if err := VerificarEnPruebas(root, e, now, consultaQueDevuelve(consulta)); err != nil {
					t.Fatal(err)
				}
				if err := Enviar(root, e, now.Add(time.Minute), func(string, []byte) (Respuesta, error) { return Respuesta{}, ErrSinRespuesta }, false); !errors.Is(err, ErrSinRespuesta) {
					t.Fatal(err)
				}
			}
			contradictoria := []byte(strings.Replace(string(consulta), "<ExistenRegistros>S</ExistenRegistros>", "<ExistenRegistros>N</ExistenRegistros>", 1))
			if err := Reconciliar(root, e, now.Add(2*time.Minute), consultaQueDevuelve(contradictoria), Consulta); err == nil {
				t.Fatal("se confirmó una consulta que niega sus propios registros")
			}
			releido, err := LeerExpediente(root, e.Carpeta())
			if err != nil || releido.Estado != "sin_respuesta" || releido.Conciliacion != nil {
				t.Fatalf("la consulta contradictoria generó evidencia: %+v %v", releido, err)
			}
		})
	}
}
