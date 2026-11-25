package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/objetos"
)

// TestSaludDice503SiLaBaseOElAlmacenNoContestan necesita KUESTOR_TEST_BD_URL y KUESTOR_TEST_S3_ENDPOINT.
func TestSaludDice503SiLaBaseOElAlmacenNoContestan(t *testing.T) {
	url, endpoint := os.Getenv("KUESTOR_TEST_BD_URL"), os.Getenv("KUESTOR_TEST_S3_ENDPOINT")
	if url == "" || endpoint == "" {
		t.Skip("sin KUESTOR_TEST_BD_URL o KUESTOR_TEST_S3_ENDPOINT")
	}
	ctx := context.Background()
	abrirAlmacen := func(endpoint, cubo string) *objetos.Almacen {
		t.Helper()
		almacen, err := objetos.Abrir(ctx, objetos.Opciones{Endpoint: endpoint, Cubo: cubo, Clave: os.Getenv("KUESTOR_TEST_S3_CLAVE"),
			Secreto: os.Getenv("KUESTOR_TEST_S3_SECRETO"), EstiloRuta: true})
		if err != nil {
			t.Fatal(err)
		}
		return almacen
	}
	salud := func(base *bd.BD, almacen *objetos.Almacen) (int, string) {
		t.Helper()
		servidor := &Servidor{Acceso: &acceso.Servicio{BD: base}, Instancia: &instancia.Servicio{BD: base, Objetos: almacen}, Trabajo: t.TempDir(), Panel: t.TempDir()}
		ts := httptest.NewServer(servidor.Handler())
		defer ts.Close()
		resp, err := http.Get(ts.URL + "/salud")
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		var cuerpo strings.Builder
		buf := make([]byte, 512)
		n, _ := resp.Body.Read(buf)
		cuerpo.Write(buf[:n])
		return resp.StatusCode, cuerpo.String()
	}

	base, err := bd.Abrir(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	sano := abrirAlmacen(endpoint, "prueba-salud")
	if err := sano.AsegurarCubo(ctx); err != nil {
		t.Fatal(err)
	}
	if code, cuerpo := salud(base, sano); code != http.StatusOK || !strings.Contains(cuerpo, `"base":"ok"`) {
		t.Fatalf("todo en orden: %d %s", code, cuerpo)
	}
	if code, cuerpo := salud(base, abrirAlmacen(endpoint, "cubo-que-no-existe-"+strings.ToLower(t.Name()[:8]))); code != http.StatusServiceUnavailable || !strings.Contains(cuerpo, `"almacen":"sin respuesta"`) || !strings.Contains(cuerpo, `"base":"ok"`) {
		t.Fatalf("cubo inexistente: %d %s", code, cuerpo)
	}
	if code, cuerpo := salud(base, abrirAlmacen("http://127.0.0.1:1", "prueba-salud")); code != http.StatusServiceUnavailable || !strings.Contains(cuerpo, `"almacen":"sin respuesta"`) {
		t.Fatalf("almacén caído: %d %s", code, cuerpo)
	}
	cerrada, err := bd.Abrir(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	cerrada.Cerrar()
	if code, cuerpo := salud(cerrada, sano); code != http.StatusServiceUnavailable || !strings.Contains(cuerpo, `"base":"sin respuesta"`) || !strings.Contains(cuerpo, `"almacen":"ok"`) {
		t.Fatalf("base cerrada: %d %s", code, cuerpo)
	}
}
