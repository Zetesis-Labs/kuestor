package config

import (
	"path/filepath"
	"strings"
	"testing"
)

const claveDePrueba = "MDEyMzQ1Njc4OTAxMjM0NTY3ODkwMTIzNDU2Nzg5MDE="

func entornoLimpio(t *testing.T, valores map[string]string) {
	t.Helper()
	for _, nombre := range []string{"BD_URL", "OBJETOS_CARPETA", "S3_ENDPOINT", "S3_REGION", "S3_CUBO", "S3_CLAVE", "S3_SECRETO", "CLAVE_SECRETOS",
		"TRABAJO", "DIRECCION", "PANEL", "COOKIE_SEGURA", "OIDC_EMISOR", "OIDC_CLIENTE", "OIDC_SECRETO", "OIDC_NOMBRE",
		"URL_PUBLICA", "MCP_AUDIENCIA", "MCP_SOLICITANTES"} {
		t.Setenv("KUESTOR_"+nombre, "")
		t.Setenv("AGRESS_"+nombre, "")
	}
	for nombre, valor := range valores {
		t.Setenv(nombre, valor)
	}
}

func TestCargarLeeLasVariablesKuestor(t *testing.T) {
	entornoLimpio(t, map[string]string{"KUESTOR_BD_URL": "postgres://nueva", "KUESTOR_S3_CLAVE": "clave", "KUESTOR_S3_SECRETO": "secreto",
		"KUESTOR_CLAVE_SECRETOS": claveDePrueba, "KUESTOR_COOKIE_SEGURA": "1", "KUESTOR_MCP_SOLICITANTES": "pasarela, otra"})
	c, err := Cargar()
	if err != nil {
		t.Fatal(err)
	}
	if c.BDURL != "postgres://nueva" || c.S3Cubo != "kuestor" || !c.CookieSegura || len(c.ClaveSecretos) != 32 ||
		len(c.MCPSolicitantes) != 2 || c.MCPSolicitantes[1] != "otra" {
		t.Errorf("%+v", c)
	}
}

func TestCargarAdmiteElPrefijoAnteriorDondeFaltaElNuevo(t *testing.T) {
	entornoLimpio(t, map[string]string{"AGRESS_BD_URL": "postgres://anterior", "AGRESS_S3_CLAVE": "clave", "AGRESS_S3_SECRETO": "secreto",
		"AGRESS_CLAVE_SECRETOS": claveDePrueba, "AGRESS_S3_CUBO": "anterior", "AGRESS_COOKIE_SEGURA": "1",
		"AGRESS_OIDC_EMISOR": "https://emisor.test", "AGRESS_OIDC_CLIENTE": "cliente", "AGRESS_URL_PUBLICA": "https://panel.test/",
		"AGRESS_MCP_AUDIENCIA": "audiencia", "AGRESS_MCP_SOLICITANTES": "pasarela"})
	c, err := Cargar()
	if err != nil {
		t.Fatal(err)
	}
	if c.BDURL != "postgres://anterior" || c.S3Cubo != "anterior" || !c.CookieSegura || len(c.ClaveSecretos) != 32 ||
		c.OIDCEmisor != "https://emisor.test" || c.URLPublica != "https://panel.test" || c.MCPAudiencia != "audiencia" ||
		len(c.MCPSolicitantes) != 1 {
		t.Errorf("%+v", c)
	}
}

func TestCargarRespetaLoQueFijaElDespliegueAnteriorFrenteALaImagen(t *testing.T) {
	entornoLimpio(t, map[string]string{"AGRESS_BD_URL": "postgres://anterior", "AGRESS_S3_CLAVE": "clave", "AGRESS_S3_SECRETO": "secreto",
		"AGRESS_CLAVE_SECRETOS": claveDePrueba, "KUESTOR_TRABAJO": "/trabajo", "AGRESS_TRABAJO": "/datos",
		"KUESTOR_COOKIE_SEGURA": "1", "AGRESS_COOKIE_SEGURA": "0", "KUESTOR_DIRECCION": "0.0.0.0:5180", "KUESTOR_PANEL": "/app/panel"})
	c, err := Cargar()
	if err != nil {
		t.Fatal(err)
	}
	if c.Trabajo != "/datos" || c.CookieSegura || c.Direccion != "0.0.0.0:5180" || c.Panel != "/app/panel" {
		t.Errorf("%+v", c)
	}
	esperadas := "AGRESS_BD_URL AGRESS_CLAVE_SECRETOS AGRESS_COOKIE_SEGURA AGRESS_S3_CLAVE AGRESS_S3_SECRETO AGRESS_TRABAJO"
	if strings.Join(c.Anteriores, " ") != esperadas {
		t.Errorf("anteriores: %v", c.Anteriores)
	}
}

func TestElCuboPorDefectoEsElQueYaUsabaUnDespliegueAnterior(t *testing.T) {
	entornoLimpio(t, map[string]string{"AGRESS_BD_URL": "postgres://anterior", "AGRESS_S3_CLAVE": "clave", "AGRESS_S3_SECRETO": "secreto",
		"AGRESS_CLAVE_SECRETOS": claveDePrueba})
	anterior, err := Cargar()
	if err != nil {
		t.Fatal(err)
	}
	entornoLimpio(t, map[string]string{"KUESTOR_BD_URL": "postgres://nueva", "KUESTOR_S3_CLAVE": "clave", "KUESTOR_S3_SECRETO": "secreto",
		"KUESTOR_CLAVE_SECRETOS": claveDePrueba})
	nueva, err := Cargar()
	if err != nil {
		t.Fatal(err)
	}
	if anterior.S3Cubo != "agress" || nueva.S3Cubo != "kuestor" || len(nueva.Anteriores) != 0 {
		t.Errorf("cubo anterior %q, cubo nuevo %q, anteriores %v", anterior.S3Cubo, nueva.S3Cubo, nueva.Anteriores)
	}
}

func TestCargarNombraLasVariablesQueFaltanConElPrefijoNuevo(t *testing.T) {
	entornoLimpio(t, nil)
	_, err := Cargar()
	if err == nil || !strings.Contains(err.Error(), "KUESTOR_BD_URL") || !strings.Contains(err.Error(), "KUESTOR_CLAVE_SECRETOS") ||
		strings.Contains(err.Error(), "AGRESS_") {
		t.Errorf("%v", err)
	}
}

func TestCarpetaDeObjetosSustituyeLasCredencialesS3(t *testing.T) {
	entornoLimpio(t, map[string]string{
		"KUESTOR_BD_URL": "postgres://prueba", "KUESTOR_CLAVE_SECRETOS": claveDePrueba,
		"KUESTOR_OBJETOS_CARPETA": t.TempDir(),
	})
	if _, err := Cargar(); err != nil {
		t.Fatal(err)
	}
}

func TestElAlmacenNoPuedeEstarDentroDelPanel(t *testing.T) {
	panel := t.TempDir()
	entornoLimpio(t, map[string]string{
		"KUESTOR_BD_URL": "postgres://prueba", "KUESTOR_CLAVE_SECRETOS": claveDePrueba,
		"KUESTOR_PANEL": panel, "KUESTOR_OBJETOS_CARPETA": filepath.Join(panel, "datos", "objetos"),
	})
	if _, err := Cargar(); err == nil || !strings.Contains(err.Error(), "KUESTOR_OBJETOS_CARPETA") {
		t.Fatalf("se esperaba rechazo de una carpeta pública: %v", err)
	}
}
