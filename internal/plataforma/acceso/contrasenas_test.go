package acceso

import (
	"strings"
	"testing"
)

func TestContrasenas(t *testing.T) {
	hash, err := HashContrasena("una contraseña larga")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=2,p=2$") {
		t.Fatalf("formato: %s", hash)
	}
	if !ComprobarContrasena(hash, "una contraseña larga") {
		t.Error("no reconoce la contraseña")
	}
	if ComprobarContrasena(hash, "otra contraseña larga") || ComprobarContrasena("basura", "x") {
		t.Error("acepta una contraseña incorrecta")
	}
	if _, err := HashContrasena("corta"); err == nil {
		t.Error("acepta una contraseña corta")
	}
}

func TestTokens(t *testing.T) {
	token, id, err := NuevoToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) < 40 || len(id) != 64 || IDDeToken(token) != id || strings.Contains(id, token) {
		t.Errorf("%s %s", token, id)
	}
	otro, _, _ := NuevoToken()
	if otro == token {
		t.Error("tokens repetidos")
	}
	password, _ := ContrasenaAleatoria()
	if len(password) != 20 {
		t.Error(password)
	}
}
