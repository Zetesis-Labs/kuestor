package servidor

import "testing"

var registries = []Registry{
	{Fuentes: map[string]Source{
		"src-a": {Ruta: "facturas-compra/M1234567 OEPM.pdf"},
		"src-b": {Ruta: "originales/bizkaia/12345678Z_0002474893.pdf"},
		"fuera": {Ruta: "../fuera.pdf"},
	}},
	{Fuentes: map[string]Source{
		"renta": {Ruta: "originales/smb/Agresión Institucional/Informe.pdf"},
	}},
}

func resolve(t *testing.T, encoded string) string {
	t.Helper()
	path, _ := ResolveRequest(encoded, RegisteredPaths(registries))
	return path
}

func TestSirveLosJSONDeDatosAsistenciaYAnalisis(t *testing.T) {
	for _, path := range []string{
		"analisis/presentaciones/estado-presentacion-303-2026-3t.json",
		"datos/indice.json",
		"datos/ejercicios/2025/lroe.json",
		"asistencia/perfil-fiscal.json",
	} {
		if got := resolve(t, path); got != path {
			t.Errorf("%s: %q", path, got)
		}
	}
}

func TestSirveUnaFuenteRegistradaConLaRutaCodificada(t *testing.T) {
	if got := resolve(t, "facturas-compra/M1234567%20OEPM.pdf"); got != "facturas-compra/M1234567 OEPM.pdf" {
		t.Errorf("%q", got)
	}
}

func TestDevuelveLaRutaRegistradaAunqueLaURLUseOtraNormalizacion(t *testing.T) {
	want := "originales/smb/Agresión Institucional/Informe.pdf"
	if got := resolve(t, "originales/smb/Agresi%C3%B3n%20Institucional/Informe.pdf"); got != want {
		t.Errorf("%q", got)
	}
}

func TestRechazaLoNoRegistradoAunqueExista(t *testing.T) {
	for _, path := range []string{
		"originales/smb/Zetesis/CV.pdf",
		"go.mod",
		"CLAUDE.md",
		"extracciones/smb/textos/x.json",
		"..%2Ffuera.pdf",
	} {
		if got, ok := ResolveRequest(path, RegisteredPaths(registries)); ok || got != "" {
			t.Errorf("%s: %q", path, got)
		}
	}
}

func TestRechazaRecorridosYCodificacionesInvalidas(t *testing.T) {
	for _, path := range []string{
		"datos/../asistencia/x.json",
		"datos/%2E%2E/CLAUDE.json",
		"datos//indice.json",
		"datos/%E0%A4%A.json",
		"datos/a%5Cb.json",
		"datos/a%00b.json",
		"datos/%2F..%2Fpanel%2Fpackage.json",
		"datos/a%2Fb.json",
		"datos/%C3.json",
	} {
		if got, ok := ResolveRequest(path, RegisteredPaths(registries)); ok || got != "" {
			t.Errorf("%s: %q", path, got)
		}
	}
}

func TestTipoSegunLaExtensionSinDistinguirMayusculas(t *testing.T) {
	for path, want := range map[string]string{
		"a/b.PDF":         "application/pdf",
		"a/b.json":        "application/json; charset=utf-8",
		"a/b.md":          "text/markdown; charset=utf-8",
		"a/b.desconocido": "application/octet-stream",
	} {
		if got := ContentType(path); got != want {
			t.Errorf("%s: %q", path, got)
		}
	}
}
