package lroeapi

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

func TestPrepararTrasladoEntreEjerciciosConOrigenInmutable(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	semilla, anulacion, alta, err := PrepararTrasladoGasto(root, now, "mueve-tienda", ane, "2024", claveTienda, "2025-01-15", "Recepción cotejada", huellaTienda(t))
	if err != nil {
		t.Fatal(err)
	}
	if !semilla.SoloPruebas || semilla.Operacion != lroe.Alta || anulacion.Operacion != lroe.Anulacion || alta.Operacion != lroe.Alta || alta.SoloPruebas || alta.Ejercicio != "2025" || alta.TrasladoOrigen != anulacion.Carpeta() || anulacion.TrasladoDestino != alta.Carpeta() || alta.Motivo != "Recepción cotejada" {
		t.Fatalf("expedientes: %+v %+v %+v", semilla, anulacion, alta)
	}
	data, err := os.ReadFile(filepath.Join(root, alta.Carpeta(), peticionFile))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "<FechaRecepcion>15-01-2025</FechaRecepcion>") || !strings.Contains(string(data), "<NumFactura>4729</NumFactura>") {
		t.Fatalf("alta destino: %s", data)
	}
	ficha, err := os.ReadFile(filepath.Join(root, anulacion.Carpeta(), expedienteFile))
	if err != nil {
		t.Fatal(err)
	}
	nuevaSemilla, nuevaAnulacion, nuevaAlta, err := PrepararTrasladoGasto(root, now.Add(time.Minute), "mueve-tienda", ane, "2024", claveTienda, "2025-01-15", "Recepción cotejada", huellaTienda(t))
	if err != nil || nuevaSemilla.Carpeta() != semilla.Carpeta() || nuevaAnulacion.Carpeta() != anulacion.Carpeta() || nuevaAlta.Carpeta() != alta.Carpeta() {
		t.Fatalf("reintento: %+v %+v %+v %v", nuevaSemilla, nuevaAnulacion, nuevaAlta, err)
	}
	despues, err := os.ReadFile(filepath.Join(root, anulacion.Carpeta(), expedienteFile))
	if err != nil || string(ficha) != string(despues) {
		t.Fatal("ficha AN0 reescrita", err)
	}
}

func consultaDestinoVacia() []byte {
	return []byte(`<?xml version="1.0"?><r:LROEPF140GastosConFacturaConsultaRespuesta xmlns:r="x"><Cabecera><Modelo>140</Modelo><Capitulo>2</Capitulo><Subcapitulo>2.1</Subcapitulo><Operacion>C00</Operacion><Ejercicio>2025</Ejercicio><ObligadoTributario><NIF>79732487C</NIF></ObligadoTributario></Cabecera><ResultadoConsulta><NumPaginaConsulta>1</NumPaginaConsulta><ExistenRegistros>N</ExistenRegistros></ResultadoConsulta></r:LROEPF140GastosConFacturaConsultaRespuesta>`)
}

func TestTrasladoBloqueaAltaDestinoHastaOrigenAnuladoYDestinoLibre(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	_, anulacion, alta, err := PrepararTrasladoGasto(root, now, "mueve-tienda", ane, "2024", claveTienda, "2025-01-15", "Recepción cotejada", huellaTienda(t))
	if err != nil {
		t.Fatal(err)
	}
	consultarLibros := func(origen, destino []byte) Envio {
		return func(_ string, peticion []byte) (Respuesta, error) {
			if strings.Contains(string(peticion), "<Ejercicio>2024</Ejercicio>") {
				return Respuesta{Tipo: "Correcto", XML: origen}, nil
			}
			return Respuesta{Tipo: "Correcto", XML: destino}, nil
		}
	}
	origenAnulado := []byte(strings.Replace(string(consultaTiendaAnulada(t)), "<NIF>12345678Z</NIF>", "<NIF>"+ane.NIF+"</NIF>", 1))
	if err := ComprobarTrasladoOrigen(root, anulacion, consultarLibros(origenAnulado, consultaDestinoVacia())); err != nil {
		t.Fatalf("destino libre antes de AN0: %v", err)
	}
	destinoOcupado := []byte(strings.Replace(string(origenAnulado), "<Ejercicio>2024</Ejercicio>", "<Ejercicio>2025</Ejercicio>", 1))
	if err := ComprobarTrasladoOrigen(root, anulacion, consultarLibros(origenAnulado, destinoOcupado)); err == nil {
		t.Fatal("AN0 con destino ocupado")
	}
	if err := ComprobarTrasladoDestino(root, alta, consultarLibros(origenAnulado, consultaDestinoVacia())); err == nil {
		t.Fatal("alta antes de AN0")
	}
	acuse := func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Correcto", XML: acuseAnulacionTienda()}, nil
	}
	if err := Enviar(root, anulacion, now.Add(3*time.Second), acuse, true); err != nil {
		t.Fatal(err)
	}
	if err := VerificarEnPruebas(root, anulacion, now.Add(4*time.Second), consultaQueDevuelve(origenAnulado)); err != nil {
		t.Fatal(err)
	}
	acuseAlta := []byte(strings.ReplaceAll(string(acuseAnulacionTienda()), "GastosConFacturaAnulacionRespuesta", "GastosConFacturaAltaModifRespuesta"))
	if err := Enviar(root, alta, now.Add(5*time.Second), func(string, []byte) (Respuesta, error) {
		return Respuesta{Tipo: "Correcto", XML: acuseAlta}, nil
	}, true); err != nil {
		t.Fatal(err)
	}
	peticionAlta, err := os.ReadFile(filepath.Join(root, alta.Carpeta(), peticionFile))
	if err != nil {
		t.Fatal(err)
	}
	consultaAlta := []byte(strings.Replace(string(comoConsulta(peticionAlta)), "<NumRegistrosTotales>2</NumRegistrosTotales>", "<NumRegistrosTotales>1</NumRegistrosTotales>", 1))
	if err := VerificarEnPruebas(root, alta, now.Add(6*time.Second), consultaQueDevuelve(consultaAlta)); err != nil {
		t.Fatal(err)
	}
	if err := Enviar(root, anulacion, now.Add(time.Minute), acuse, false); err != nil {
		t.Fatal(err)
	}
	nueva := filepath.Join(root, "originales/lroe/servicio/2026-10-26T100000")
	if err := os.MkdirAll(nueva, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nueva, "140-2024-2.1-p1.xml"), origenAnulado, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := VerificarEnReal(root, anulacion, now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := ComprobarTrasladoDestino(root, alta, consultarLibros(origenAnulado, consultaDestinoVacia())); err != nil {
		t.Fatalf("origen anulado, destino libre: %v", err)
	}
	origenActivo := []byte(strings.Replace(string(origenAnulado), "<EstadoRegistro>Anulado</EstadoRegistro>", "<EstadoRegistro>Correcto</EstadoRegistro>", 1))
	if err := ComprobarTrasladoDestino(root, alta, consultarLibros(origenActivo, consultaDestinoVacia())); err == nil {
		t.Error("origen activo")
	}
	if err := ComprobarTrasladoDestino(root, alta, consultarLibros(origenAnulado, destinoOcupado)); err == nil {
		t.Error("destino ocupado")
	}
}

func TestTrasladoRecuperaFichaDeAltaDestinoSinReescribirPeticion(t *testing.T) {
	root := arbolConConsultaAnulacion(t)
	_, anulacion, alta, err := PrepararTrasladoGasto(root, now, "mueve-tienda", ane, "2024", claveTienda, "2025-01-15", "Recepción cotejada", huellaTienda(t))
	if err != nil {
		t.Fatal(err)
	}
	peticionRuta := filepath.Join(root, alta.Carpeta(), peticionFile)
	antes, err := os.ReadFile(peticionRuta)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, alta.Carpeta(), expedienteFile)); err != nil {
		t.Fatal(err)
	}
	_, otraAnulacion, otraAlta, err := PrepararTrasladoGasto(root, now.Add(time.Minute), "mueve-tienda", ane, "2024", claveTienda, "2025-01-15", "Recepción cotejada", huellaTienda(t))
	if err != nil {
		t.Fatal(err)
	}
	despues, err := os.ReadFile(peticionRuta)
	if err != nil || string(antes) != string(despues) || otraAlta.Carpeta() != alta.Carpeta() || otraAnulacion.Carpeta() != anulacion.Carpeta() {
		t.Fatalf("recuperación: %+v %+v %v", otraAnulacion, otraAlta, err)
	}
}
