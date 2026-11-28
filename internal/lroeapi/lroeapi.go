// Package lroeapi habla con el LROE de Batuz con el certificado del titular: consulta y deja cada página como original
// en originales/lroe/servicio/<fecha>T<hora>/, y escribe (alta, modificación, anulación) por expedientes de
// originales/lroe/envios/. Guarda el certificado fuera del repositorio, en ~/.config/archivo-fiscal/lroe/, y nunca la
// contraseña: llega con cada consulta o envío. Las reglas del formato están en nucleo/lroe.
package lroeapi

import (
	"bytes"
	"compress/gzip"
	"crypto/tls"
	"crypto/x509"
	"encoding/asn1"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"software.sslmate.com/src/go-pkcs12"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/jsonorden"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

const (
	Consulta   = "https://sarrerak.bizkaia.eus/N3B4001M/kontsulta"
	configDir  = ".config/archivo-fiscal/lroe"
	certFile   = "certificado.p12"
	holderFile = "titular.json"
	recordFile = "consulta.json"
	bodyLimit  = 64 << 20
	maxPages   = 100
)

// Titular describe el certificado guardado y la persona a cuyo nombre se consulta.
type Titular struct {
	Obligado lroe.Obligado `json:"obligado"`
	Sujeto   string        `json:"sujeto"`
	Emisor   string        `json:"emisor"`
	Caduca   string        `json:"caduca"`
	SHA256   string        `json:"sha256"`
	Guardado string        `json:"guardado"`
}

// Directorio es donde se guarda el certificado: ARCHIVO_LROE_DIR o ~/.config/archivo-fiscal/lroe.
func Directorio() (string, error) {
	if dir := strings.TrimSpace(os.Getenv("ARCHIVO_LROE_DIR")); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, configDir), nil
}

// Leer devuelve el titular del certificado guardado, o nil si no hay ninguno.
func Leer(dir string) (*Titular, error) {
	var holder Titular
	err := archivos.ReadJSON(filepath.Join(dir, holderFile), &holder)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if _, err := os.Stat(filepath.Join(dir, certFile)); err != nil {
		return nil, nil
	}
	return &holder, nil
}

var (
	oidGivenName = asn1.ObjectIdentifier{2, 5, 4, 42}
	oidSurname   = asn1.ObjectIdentifier{2, 5, 4, 4}
)

func decode(p12 []byte, password string) (tls.Certificate, *x509.Certificate, error) {
	key, leaf, chain, err := pkcs12.DecodeChain(p12, password)
	if err != nil {
		if errors.Is(err, pkcs12.ErrIncorrectPassword) {
			return tls.Certificate{}, nil, fmt.Errorf("contraseña incorrecta")
		}
		return tls.Certificate{}, nil, fmt.Errorf("el archivo no es un certificado PKCS#12 válido: %w", err)
	}
	certificate := tls.Certificate{Certificate: [][]byte{leaf.Raw}, PrivateKey: key, Leaf: leaf}
	for _, ca := range chain {
		certificate.Certificate = append(certificate.Certificate, ca.Raw)
	}
	return certificate, leaf, nil
}

// Guardar comprueba el certificado con su contraseña y lo guarda con permisos 0600 junto a su titular; la contraseña
// no se guarda.
func Guardar(dir string, p12 []byte, password string, now time.Time) (Titular, error) {
	_, leaf, err := decode(p12, password)
	if err != nil {
		return Titular{}, err
	}
	if now.Before(leaf.NotBefore) || now.After(leaf.NotAfter) {
		return Titular{}, fmt.Errorf("el certificado no está vigente: válido del %s al %s",
			leaf.NotBefore.Local().Format(time.DateOnly), leaf.NotAfter.Local().Format(time.DateOnly))
	}
	if !slices.Contains(leaf.ExtKeyUsage, x509.ExtKeyUsageClientAuth) {
		return Titular{}, fmt.Errorf("el certificado no permite autenticarse como cliente")
	}
	var given, surname string
	for _, name := range leaf.Subject.Names {
		value, _ := name.Value.(string)
		switch {
		case name.Type.Equal(oidGivenName):
			given = value
		case name.Type.Equal(oidSurname):
			surname = value
		}
	}
	obligado, err := lroe.ObligadoDeCertificado(leaf.Subject.SerialNumber, given, surname)
	if err != nil {
		return Titular{}, err
	}
	holder := Titular{Obligado: obligado, Sujeto: leaf.Subject.CommonName, Emisor: leaf.Issuer.CommonName,
		Caduca: leaf.NotAfter.Local().Format(time.DateOnly), SHA256: archivos.DigestBytes(p12), Guardado: now.Format(time.RFC3339)}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return Titular{}, err
	}
	if err := writePrivate(filepath.Join(dir, certFile), p12); err != nil {
		return Titular{}, err
	}
	if err := writePrivate(filepath.Join(dir, holderFile), jsonorden.Marshal(holder)); err != nil {
		return Titular{}, err
	}
	return holder, nil
}

func writePrivate(path string, data []byte) error {
	temporary := path + ".tmp"
	if err := os.WriteFile(temporary, data, 0o600); err != nil {
		return err
	}
	return os.Rename(temporary, path)
}

// Respuesta es lo que devuelve el servicio: el XML ya descomprimido y sus cabeceras eus-bizkaia-n3-*.
type Respuesta struct {
	Tipo, Codigo, Mensaje, Identificativo string
	XML                                   []byte
}

// Envio manda una petición de consulta con su cabecera eus-bizkaia-n3-data.
type Envio func(cabecera string, peticion []byte) (Respuesta, error)

// Conectar abre el certificado guardado con su contraseña y devuelve el envío al servicio de consulta.
func Conectar(dir, password string) (Envio, error) {
	return ConectarA(dir, password, Consulta)
}

func clientWith(certificate tls.Certificate) (*http.Client, error) {
	roots, err := x509.SystemCertPool()
	if err != nil {
		return nil, err
	}
	return &http.Client{Timeout: Espera, Transport: &http.Transport{
		TLSClientConfig: &tls.Config{Certificates: []tls.Certificate{certificate}, RootCAs: roots, MinVersion: tls.VersionTLS12}}}, nil
}

// Espera es cuánto se aguarda la respuesta del LROE antes de darla por perdida.
const Espera = 2 * time.Minute

// ErrSinConsulta es el error de lo que necesita una consulta del LROE guardada cuando todavía no hay ninguna.
var ErrSinConsulta = errors.New("todavía no hay ninguna consulta del LROE: sincroniza el libro")

// ErrSinRespuesta es el error de un envío o consulta que el LROE no contestó a tiempo.
var ErrSinRespuesta = errors.New("Batuz no ha contestado en 2 minutos")

func sinRespuesta(err error) error {
	var timeout net.Error
	if errors.As(err, &timeout) && timeout.Timeout() {
		return ErrSinRespuesta
	}
	return fmt.Errorf("sin respuesta del LROE: %w", err)
}

func send(client *http.Client, url, cabecera string, peticion []byte) (Respuesta, error) {
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	writer.Write(peticion)
	if err := writer.Close(); err != nil {
		return Respuesta{}, err
	}
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(compressed.Bytes()))
	if err != nil {
		return Respuesta{}, err
	}
	request.Header.Set("Accept-Encoding", "gzip")
	request.Header.Set("Content-Encoding", "gzip")
	request.Header.Set("Content-Type", "application/octet-stream")
	request.Header.Set("eus-bizkaia-n3-version", "1.0")
	request.Header.Set("eus-bizkaia-n3-content-type", "application/xml")
	request.Header.Set("eus-bizkaia-n3-data", cabecera)
	response, err := client.Do(request)
	if err != nil {
		return Respuesta{}, sinRespuesta(err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(io.LimitReader(response.Body, bodyLimit))
	if err != nil {
		return Respuesta{}, err
	}
	if len(body) > 2 && body[0] == 0x1f && body[1] == 0x8b {
		reader, err := gzip.NewReader(bytes.NewReader(body))
		if err != nil {
			return Respuesta{}, err
		}
		if body, err = io.ReadAll(io.LimitReader(reader, bodyLimit)); err != nil {
			return Respuesta{}, err
		}
	}
	result := Respuesta{Tipo: response.Header.Get("eus-bizkaia-n3-tipo-respuesta"),
		Codigo: response.Header.Get("eus-bizkaia-n3-codigo-respuesta"), Mensaje: response.Header.Get("eus-bizkaia-n3-mensaje-respuesta"),
		Identificativo: response.Header.Get("eus-bizkaia-n3-identificativo"), XML: body}
	if response.StatusCode != http.StatusOK {
		return result, fmt.Errorf("el LROE respondió HTTP %d %s %s", response.StatusCode, result.Codigo, result.Mensaje)
	}
	return result, nil
}

type page struct {
	Ruta           string `json:"ruta"`
	Ejercicio      string `json:"ejercicio"`
	Subcapitulo    string `json:"subcapitulo"`
	Pagina         int    `json:"pagina"`
	Registros      int    `json:"registros"`
	Identificativo string `json:"identificativo"`
	data           []byte
	rows           []*jsonorden.Object
}

type record struct {
	Version  int    `json:"version"`
	Momento  string `json:"momento"`
	Servicio string `json:"servicio"`
	Obligado string `json:"obligado"`
	Criterio string `json:"criterio"`
	Paginas  []page `json:"paginas"`
}

// Sincronizar consulta cada subcapítulo de cada ejercicio, página a página, y guarda las respuestas en una carpeta
// nueva si alguna anotación difiere o hay un intento real posterior que necesita evidencia; nada se escribe si una página falla.
func Sincronizar(root string, momento time.Time, titular Titular, ejercicios []string, enviar Envio) (string, bool, error) {
	return SincronizarEn(root, momento, titular, ejercicios, enviar, Consulta)
}

// SincronizarEn guarda como procedencia el destino efectivo de la consulta.
func SincronizarEn(root string, momento time.Time, titular Titular, ejercicios []string, enviar Envio, destino string) (string, bool, error) {
	if destino != Consulta && destino != ConsultaPruebas {
		return "", false, fmt.Errorf("destino de consulta LROE no admitido: %q", destino)
	}
	if len(ejercicios) == 0 {
		return "", false, fmt.Errorf("sin ejercicios que consultar")
	}
	var pages []page
	for _, year := range ejercicios {
		for _, subchapter := range lroe.Subcapitulos {
			found, err := consultar(enviar, titular.Obligado, subchapter, year, momento)
			if err != nil {
				return "", false, err
			}
			pages = append(pages, found...)
		}
	}
	summary := describe(pages)
	if previous, ok := latest(root); ok && sameRecords(root, previous, pages, destino) {
		conservar := false
		if destino == Consulta {
			var err error
			conservar, err = requiereConsultaTrasIntento(root, previous, titular.Obligado.NIF, ejercicios, momento)
			if err != nil {
				return "", false, err
			}
		}
		if !conservar {
			return fmt.Sprintf("LROE sin cambios desde la consulta de %s: %s.", filepath.Base(previous), summary), false, nil
		}
	}
	folder := filepath.Join(root, filepath.FromSlash(filepath.Dir(pages[0].Ruta)))
	if _, err := os.Stat(folder); err == nil {
		return "", false, fmt.Errorf("ya existe %s; no se sobrescribe un original", archivos.Relative(root, folder))
	}
	staging := folder + ".parcial"
	if err := os.MkdirAll(staging, 0o755); err != nil {
		return "", false, err
	}
	for _, item := range pages {
		if err := os.WriteFile(filepath.Join(staging, filepath.Base(item.Ruta)), item.data, 0o644); err != nil {
			os.RemoveAll(staging)
			return "", false, err
		}
	}
	trace := record{Version: 1, Momento: momento.Format(time.RFC3339), Servicio: destino, Obligado: titular.Obligado.NIF,
		Criterio: lroe.Criterio, Paginas: pages}
	if err := os.WriteFile(filepath.Join(staging, recordFile), jsonorden.Marshal(trace), 0o644); err != nil {
		os.RemoveAll(staging)
		return "", false, err
	}
	if err := os.Rename(staging, folder); err != nil {
		os.RemoveAll(staging)
		return "", false, err
	}
	return fmt.Sprintf("LROE consultado en %s: %s.", archivos.Relative(root, folder), summary), true, nil
}

func requiereConsultaTrasIntento(root, previous, nif string, ejercicios []string, momento time.Time) (bool, error) {
	var traza record
	if err := archivos.ReadJSON(filepath.Join(previous, recordFile), &traza); err != nil {
		return false, fmt.Errorf("consulta previa %s: %w", previous, err)
	}
	if traza.Obligado != nif {
		return true, nil
	}
	consultaAnterior, err := time.Parse(time.RFC3339, traza.Momento)
	if err != nil {
		return false, fmt.Errorf("consulta previa %s: momento inválido: %w", previous, err)
	}
	expedientes, err := Expedientes(root)
	if err != nil {
		return false, err
	}
	for _, e := range expedientes {
		if e.Real == nil || e.Obligado.NIF != nif || !slices.Contains(ejercicios, e.Ejercicio) {
			continue
		}
		intento, err := time.Parse(time.RFC3339, e.Real.Momento)
		if err != nil {
			return false, fmt.Errorf("intento real de %s: momento inválido: %w", e.Carpeta(), err)
		}
		if !intento.Before(consultaAnterior) {
			if !momento.After(intento) {
				return false, fmt.Errorf("la consulta debe ser posterior al intento real de %s", e.Carpeta())
			}
			return true, nil
		}
	}
	return false, nil
}

// consultar pide un subcapítulo de un ejercicio página a página hasta que el servicio dice que no hay más.
func consultar(enviar Envio, obligado lroe.Obligado, subchapter lroe.Subcapitulo, year string, momento time.Time) ([]page, error) {
	var pages []page
	for number := 1; ; number++ {
		if number > maxPages {
			return nil, fmt.Errorf("más de %d páginas en %s %s", maxPages, year, subchapter.Codigo)
		}
		response, err := enviar(lroe.Cabecera(obligado, subchapter, year), lroe.Peticion(obligado, subchapter, year, number))
		if err != nil {
			return nil, fmt.Errorf("consulta %s del %s: %w", subchapter.Codigo, year, err)
		}
		if response.Tipo != "Correcto" {
			return nil, fmt.Errorf("el LROE rechazó la consulta %s del %s: %s %s %s", subchapter.Codigo, year,
				response.Tipo, response.Codigo, response.Mensaje)
		}
		info, rows, err := lroe.Leer(subchapter, response.XML)
		if err != nil {
			return nil, fmt.Errorf("consulta %s del %s, página %d: %w", subchapter.Codigo, year, number, err)
		}
		pages = append(pages, page{Ruta: lroe.Ruta(momento, subchapter, year, number), Ejercicio: year,
			Subcapitulo: subchapter.Codigo, Pagina: number, Registros: len(rows), Identificativo: response.Identificativo,
			data: response.XML, rows: rows})
		if !info.Mas {
			return pages, nil
		}
	}
}

func describe(pages []page) string {
	type total struct {
		year, code string
		count      int
	}
	var totals []total
	for _, item := range pages {
		if item.Pagina == 1 {
			totals = append(totals, total{item.Ejercicio, item.Subcapitulo, 0})
		}
		totals[len(totals)-1].count += item.Registros
	}
	parts := make([]string, len(totals))
	for i, item := range totals {
		parts[i] = fmt.Sprintf("%s del %s, %d registros", name(item.code), item.year, item.count)
	}
	return strings.Join(parts, "; ")
}

func name(code string) string {
	switch code {
	case lroe.Gastos.Codigo:
		return "gastos con factura"
	case lroe.GastosSinFactura.Codigo:
		return "gastos sin factura"
	case lroe.IngresosConSG.Codigo:
		return "facturas emitidas con software garante"
	case lroe.IngresosSinSG.Codigo:
		return "facturas emitidas sin software garante"
	case lroe.BienesAlta.Codigo:
		return "bienes de inversión dados de alta"
	case lroe.BienesMejora.Codigo:
		return "mejoras de bienes de inversión"
	case lroe.BienesBaja.Codigo:
		return "bajas de bienes afectos o de inversión"
	case lroe.BienesRegularizacion.Codigo:
		return "regularizaciones anuales de bienes de inversión"
	}
	return "subcapítulo " + code
}

// latest es la carpeta de la consulta más reciente ya guardada.
func latest(root string) (string, bool) {
	folders, _ := filepath.Glob(filepath.Join(root, filepath.FromSlash(lroe.Carpeta), "*T*"))
	var complete []string
	for _, folder := range folders {
		if !strings.HasSuffix(folder, ".parcial") {
			complete = append(complete, folder)
		}
	}
	if len(complete) == 0 {
		return "", false
	}
	slices.Sort(complete)
	return complete[len(complete)-1], true
}

// sameRecords compara las anotaciones, no los bytes: cada respuesta lleva la hora de la consulta.
func sameRecords(root, folder string, pages []page, destino string) bool {
	data, err := os.ReadFile(filepath.Join(folder, recordFile))
	if err != nil {
		return false
	}
	var previous record
	if json.Unmarshal(data, &previous) != nil || (previous.Servicio != destino && !(previous.Servicio == "" && destino == Consulta)) {
		return false
	}
	saved, _ := filepath.Glob(filepath.Join(folder, "*.xml"))
	if len(saved) != len(pages) {
		return false
	}
	for _, item := range pages {
		data, err := os.ReadFile(filepath.Join(folder, filepath.Base(item.Ruta)))
		if err != nil {
			return false
		}
		subchapter, ok := lroe.DeRuta(filepath.ToSlash(filepath.Join(folder, filepath.Base(item.Ruta))))
		if !ok {
			return false
		}
		_, rows, err := lroe.Leer(subchapter, data)
		if err != nil || len(rows) != len(item.rows) {
			return false
		}
		for i := range rows {
			if !bytes.Equal(jsonorden.Marshal(rows[i]), jsonorden.Marshal(item.rows[i])) {
				return false
			}
		}
	}
	for _, sub := range []lroe.Subcapitulo{lroe.BienesAlta, lroe.BienesMejora, lroe.BienesBaja, lroe.BienesRegularizacion} {
		var antes, ahora [][]byte
		for _, item := range pages {
			if item.Subcapitulo != sub.Codigo {
				continue
			}
			guardada, err := os.ReadFile(filepath.Join(folder, filepath.Base(item.Ruta)))
			if err != nil {
				return false
			}
			antes = append(antes, guardada)
			ahora = append(ahora, item.data)
		}
		if len(ahora) == 0 {
			continue
		}
		anteriores, errAntes := lroe.LeerBienesConsultados(sub, antes...)
		actuales, errAhora := lroe.LeerBienesConsultados(sub, ahora...)
		if errAntes != nil || errAhora != nil || len(anteriores) != len(actuales) {
			return false
		}
		huellas := make(map[string]string, len(anteriores))
		for _, bien := range anteriores {
			huellas[bien.Clave] = bien.Huella
		}
		for _, bien := range actuales {
			if huellas[bien.Clave] != bien.Huella {
				return false
			}
		}
	}
	return true
}

// ClienteConCertificado abre un cliente TLS para otros servicios de Bizkaia sin conservar la contraseña ni seguir redirecciones.
func ClienteConCertificado(dir, password string) (*http.Client, error) {
	p12, err := os.ReadFile(filepath.Join(dir, certFile))
	if err != nil {
		return nil, fmt.Errorf("no hay certificado guardado: %w", err)
	}
	certificate, leaf, err := decode(p12, password)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if now.Before(leaf.NotBefore) || now.After(leaf.NotAfter) {
		return nil, fmt.Errorf("el certificado está fuera de su período de validez")
	}
	client, err := clientWith(certificate)
	if err != nil {
		return nil, err
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return client, nil
}
