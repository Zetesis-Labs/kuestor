// Package secretos cifra con AES-256-GCM los secretos de cada obligado antes de guardarlos en la base de datos.
// La clave vive fuera de la base (KUESTOR_CLAVE_SECRETOS); la contraseña del certificado nunca pasa por aquí.
package secretos

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
)

// Cifrar devuelve el nonce y el texto cifrado de claro con la clave de 32 bytes.
func Cifrar(clave, claro []byte) (nonce, cifrado []byte, err error) {
	gcm, err := modo(clave)
	if err != nil {
		return nil, nil, err
	}
	nonce = make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	return nonce, gcm.Seal(nil, nonce, claro, nil), nil
}

// Descifrar recupera el texto claro; falla si la clave o los datos no son los originales.
func Descifrar(clave, nonce, cifrado []byte) ([]byte, error) {
	gcm, err := modo(clave)
	if err != nil {
		return nil, err
	}
	claro, err := gcm.Open(nil, nonce, cifrado, nil)
	if err != nil {
		return nil, fmt.Errorf("no se pudo descifrar el secreto: clave distinta o datos alterados")
	}
	return claro, nil
}

func modo(clave []byte) (cipher.AEAD, error) {
	if len(clave) != 32 {
		return nil, fmt.Errorf("la clave de secretos debe tener 32 bytes, tiene %d", len(clave))
	}
	block, err := aes.NewCipher(clave)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
