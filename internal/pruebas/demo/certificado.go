package demo

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"math/big"
	"time"

	"software.sslmate.com/src/go-pkcs12"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

var (
	oidNombrePila = asn1.ObjectIdentifier{2, 5, 4, 42}
	oidApellidos  = asn1.ObjectIdentifier{2, 5, 4, 4}
)

func certificadoDe(o lroe.Obligado, contrasena string, ahora time.Time) ([]byte, error) {
	clave, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	serie, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 62))
	if err != nil {
		return nil, err
	}
	sujeto := pkix.Name{CommonName: o.NombreCompleto() + " - NIF " + o.NIF + " (demostración)", SerialNumber: "IDCES-" + o.NIF, Country: []string{"ES"},
		ExtraNames: []pkix.AttributeTypeAndValue{{Type: oidNombrePila, Value: o.Nombre}, {Type: oidApellidos, Value: o.Apellido1 + " " + o.Apellido2}}}
	plantilla := &x509.Certificate{SerialNumber: serie, Subject: sujeto, Issuer: sujeto, NotBefore: ahora.AddDate(-1, 0, 0), NotAfter: ahora.AddDate(3, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, plantilla, plantilla, &clave.PublicKey, clave)
	if err != nil {
		return nil, err
	}
	hoja, err := x509.ParseCertificate(der)
	if err != nil {
		return nil, err
	}
	return pkcs12.Modern.Encode(clave, hoja, nil, contrasena)
}
