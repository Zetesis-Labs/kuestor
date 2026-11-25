package modelo349

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

func TestPresentacionColectivaConservaHoraDeCadaSujeto(t *testing.T) {
	datos, err := os.ReadFile("testdata/zip-bila/colectivo/BFADAT.txt")
	if err != nil {
		t.Fatal(err)
	}
	declaraciones, presentador, err := LeerSoporteColectivo(datos)
	if err != nil {
		t.Fatal(err)
	}
	lote := LotePresentacion{Declaraciones: declaraciones, Presentador: presentador}
	contexto := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "04:50:32", SelloElectronico: "BFA ENSAYO"}
	contextos := []ContextoDocumento{contexto, contexto, contexto}
	contextos[2].HoraGeneracion = "04:50:33"
	got, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", contextos)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(got.XML, []byte("HORA='04:50:33'")) {
		t.Fatal("el segundo declarante hereda la hora del presentador")
	}
	if bytes.Count(got.XML, []byte("HORA='04:50:32'")) != 2 || bytes.Count(got.XML, []byte("HORA='04:50:33'")) != 1 {
		t.Fatal("los contextos no siguen el orden de los sujetos")
	}
	z, err := zip.NewReader(bytes.NewReader(got.Fichero), int64(len(got.Fichero)))
	if err != nil {
		t.Fatal(err)
	}
	r, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	contenido, err := io.ReadAll(r)
	r.Close()
	if err != nil || !bytes.Equal(contenido, got.XML) {
		t.Fatal("el ZIP no conserva el XML con ambos relojes", err)
	}
	for _, cantidad := range []int{0, 2, 4} {
		if _, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", make([]ContextoDocumento, cantidad)); err == nil {
			t.Fatalf("acepta %d contextos", cantidad)
		}
	}
	contextos[2].HoraGeneracion = "hora inválida"
	if _, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", contextos); err == nil {
		t.Fatal("no valida el reloj del último declarante")
	}
	contextos[2] = contexto
	explicita, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", contextos)
	if err != nil {
		t.Fatal(err)
	}
	anterior, err := GenerarPresentacionColectiva(lote, "bila-349.349", "C", contexto)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(explicita.Fichero, anterior.Fichero) {
		t.Fatal("cambió la API de contexto común")
	}

}

func TestPresentacionColectivaRechazaRelojesDeFicheroDistintosAlPresentador(t *testing.T) {
	datos, err := os.ReadFile("testdata/zip-bila/colectivo/BFADAT.txt")
	if err != nil {
		t.Fatal(err)
	}
	declaraciones, presentador, err := LeerSoporteColectivo(datos)
	if err != nil {
		t.Fatal(err)
	}
	lote := LotePresentacion{Declaraciones: declaraciones, Presentador: presentador}
	contexto := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "04:50:32", SelloElectronico: "BFA ENSAYO",
		FechaCreacionFichero: "26/10/2026", HoraCreacionFichero: "04:50:40", FechaCreacionZIP: "26/10/2026", HoraCreacionZIP: "04:50:41"}
	contextos := []ContextoDocumento{contexto, contexto, contexto}
	referencia, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", contextos)
	if err != nil {
		t.Fatal(err)
	}
	contextos[2].HoraCreacionZIP = "04:50:59"
	if _, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", contextos); err == nil || !strings.Contains(err.Error(), "contexto 2") {
		t.Fatalf("un reloj de ZIP distinto en un declarante se ignoró en silencio: %v", err)
	}
	contextos[2] = contexto
	contextos[1].FechaCreacionFichero, contextos[1].HoraCreacionFichero = "27/10/2026", "04:50:40"
	if _, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", contextos); err == nil || !strings.Contains(err.Error(), "contexto 1") {
		t.Fatalf("una fecha de fichero distinta en un declarante se ignoró en silencio: %v", err)
	}
	contextos[1] = contexto
	contextos[1].FechaCreacionFichero, contextos[1].HoraCreacionFichero, contextos[1].FechaCreacionZIP, contextos[1].HoraCreacionZIP = "", "", "", ""
	heredado, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", contextos)
	if err != nil {
		t.Fatalf("un declarante sin relojes de fichero debe heredar los del presentador: %v", err)
	}
	if !bytes.Equal(heredado.Fichero, referencia.Fichero) {
		t.Fatal("heredar los relojes del presentador cambió el fichero")
	}
	presentadorPorDefecto := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "04:50:32", SelloElectronico: "BFA ENSAYO"}
	explicito := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "04:50:32", SelloElectronico: "BFA ENSAYO",
		FechaCreacionFichero: "26/10/2026", HoraCreacionFichero: "04:50:32", FechaCreacionZIP: "26/10/2026", HoraCreacionZIP: "04:50:32"}
	porDefecto, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", []ContextoDocumento{presentadorPorDefecto, presentadorPorDefecto, presentadorPorDefecto})
	if err != nil {
		t.Fatal(err)
	}
	equivalente, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", []ContextoDocumento{presentadorPorDefecto, presentadorPorDefecto, explicito})
	if err != nil {
		t.Fatalf("un declarante que indica el mismo instante que el presentador toma por defecto no debe rechazarse: %v", err)
	}
	if !bytes.Equal(porDefecto.Fichero, equivalente.Fichero) {
		t.Fatal("un instante explícito equivalente cambió el fichero")
	}
	explicito.HoraCreacionZIP = "04:50:33"
	if _, err := GenerarPresentacionColectivaConContextos(lote, "bila-349.349", "C", []ContextoDocumento{presentadorPorDefecto, presentadorPorDefecto, explicito}); err == nil || !strings.Contains(err.Error(), "contexto 2") {
		t.Fatalf("un ZIP distinto del instante por defecto del presentador se ignoró: %v", err)
	}
}
