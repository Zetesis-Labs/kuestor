package secretos

import (
	"bytes"
	"testing"
)

func TestIdaYVuelta(t *testing.T) {
	clave := bytes.Repeat([]byte{7}, 32)
	nonce, cifrado, err := Cifrar(clave, []byte("clave de holded"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(cifrado, []byte("holded")) {
		t.Fatal("el cifrado conserva el texto claro")
	}
	claro, err := Descifrar(clave, nonce, cifrado)
	if err != nil || string(claro) != "clave de holded" {
		t.Fatalf("%q %v", claro, err)
	}
}

func TestOtraClaveFalla(t *testing.T) {
	nonce, cifrado, _ := Cifrar(bytes.Repeat([]byte{1}, 32), []byte("p12"))
	if _, err := Descifrar(bytes.Repeat([]byte{2}, 32), nonce, cifrado); err == nil {
		t.Fatal("descifró con otra clave")
	}
	if _, _, err := Cifrar([]byte("corta"), []byte("x")); err == nil {
		t.Fatal("aceptó una clave corta")
	}
}
