// Package acceso identifica a las personas que entran al producto: contraseñas con argon2id o un proveedor OIDC
// vinculado por la tabla identidad, sesiones con cookie y pertenencia a obligados.
package acceso

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonTiempo   = 2
	argonMemoria  = 64 * 1024
	argonHilos    = 2
	argonLongitud = 32
)

// HashContrasena deriva un hash argon2id con sal aleatoria, en el formato estándar $argon2id$.
func HashContrasena(contrasena string) (string, error) {
	if len(contrasena) < 8 {
		return "", fmt.Errorf("la contraseña debe tener al menos 8 caracteres")
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	hash := argon2.IDKey([]byte(contrasena), salt, argonTiempo, argonMemoria, argonHilos, argonLongitud)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemoria, argonTiempo, argonHilos,
		base64.RawStdEncoding.EncodeToString(salt), base64.RawStdEncoding.EncodeToString(hash)), nil
}

// ComprobarContrasena dice si la contraseña corresponde al hash guardado.
func ComprobarContrasena(hash, contrasena string) bool {
	parts := strings.Split(hash, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	var memory, iterations uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &iterations, &threads); err != nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(contrasena), salt, iterations, memory, threads, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// NuevoToken genera el valor de la cookie y el identificador con el que se guarda la sesión (su huella).
func NuevoToken() (token, id string, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", "", err
	}
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, IDDeToken(token), nil
}

// IDDeToken es la huella del valor de la cookie; la base de datos nunca guarda el valor en claro.
func IDDeToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// ContrasenaAleatoria genera una contraseña inicial legible de 20 caracteres.
func ContrasenaAleatoria() (string, error) {
	const alphabet = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKMNPQRSTUVWXYZ23456789"
	raw := make([]byte, 20)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	out := make([]byte, len(raw))
	for i, b := range raw {
		out[i] = alphabet[int(b)%len(alphabet)]
	}
	return string(out), nil
}
