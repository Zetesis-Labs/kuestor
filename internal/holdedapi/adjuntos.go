package holdedapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
)

const (
	CarpetaAdjuntos    = "originales/holded/adjuntos"
	InventarioAdjuntos = "inventarios/adjuntos-holded.json"
	origenAdjuntos     = "API v2 de Holded, solo lectura: GET /invoices|credit-notes/{id}/pdf y GET /purchases/{id}/attachments[/{nombre}]"
	adjuntoLimite      = 64 << 20
	maxReintentos      = 5
	TipoIngreso        = "ingreso"
)

var (
	pausaEntreDescargas = 700 * time.Millisecond
	esperaReintento     = 15 * time.Second
)

// DocumentoAdjunto es un documento de Holded del que se quiere bajar el PDF; Ruta es el recurso de la API (invoices o
// credit-notes).
type DocumentoAdjunto struct {
	ID          string
	Tipo        string
	Ruta        string
	Numero      string
	Contraparte string
}

// FilaAdjunto es una fila de inventarios/adjuntos-holded.json: un fichero bajado. Las de tipo «compra» son los
// adjuntos de compras que se bajaron hasta el 22/10/2026.
type FilaAdjunto struct {
	ID            string `json:"id_holded"`
	Tipo          string `json:"tipo"`
	Numero        string `json:"numero_documento"`
	Contraparte   string `json:"contraparte"`
	Adjunto       string `json:"nombre_adjunto"`
	Ruta          string `json:"ruta"`
	SHA256        string `json:"sha256"`
	Bytes         int64  `json:"bytes"`
	FechaDescarga string `json:"fecha_descarga"`
}

type inventarioAdjuntos struct {
	Version  int           `json:"version"`
	Origen   string        `json:"origen"`
	Adjuntos []FilaAdjunto `json:"adjuntos"`
}

type referencia struct {
	ID          string `json:"id"`
	Numero      string `json:"document_number"`
	Contraparte string `json:"contact_name"`
	Borrador    bool   `json:"draft"`
}

// Emitidas lista en la API las facturas y los abonos de venta que no son borradores: los documentos de los que se
// baja el PDF.
func (c Cliente) Emitidas() ([]DocumentoAdjunto, error) {
	var resultado []DocumentoAdjunto
	for _, ruta := range []string{"invoices", "credit-notes"} {
		items, err := c.list(ruta, nil)
		if err != nil {
			return nil, err
		}
		referencias, err := decodeAll[referencia](items)
		if err != nil {
			return nil, err
		}
		for _, ref := range referencias {
			if ref.ID != "" && !ref.Borrador {
				resultado = append(resultado, DocumentoAdjunto{ref.ID, TipoIngreso, ruta, ref.Numero, ref.Contraparte})
			}
		}
	}
	return resultado, nil
}

// PDFEmitidas baja el PDF de cada factura y abono emitidos en Holded que aún no esté en originales/holded/adjuntos/
// y lo anota en inventarios/adjuntos-holded.json; maximo limita los ficheros nuevos de una ejecución (0 = sin tope).
// Es lo único que Kuestor toma de Holded (ADR 0010).
func PDFEmitidas(root, hoy string, c Cliente, maximo int) (string, int, error) {
	documentos, err := c.Emitidas()
	if err != nil {
		return "", 0, err
	}
	return bajar(root, hoy, &c, documentos, maximo)
}

type respuesta struct {
	estado int
	cuerpo []byte
}

func (c Cliente) obtener(ruta string, aceptar string) (respuesta, error) {
	for intento := 0; ; intento++ {
		peticion, err := http.NewRequest(http.MethodGet, c.Base+ruta, nil)
		if err != nil {
			return respuesta{}, err
		}
		peticion.Header.Set("Authorization", "Bearer "+c.Clave)
		peticion.Header.Set("Accept", aceptar)
		resp, err := c.HTTP.Do(peticion)
		if err != nil {
			return respuesta{}, fmt.Errorf("holded %s: %w", ruta, err)
		}
		cuerpo, err := io.ReadAll(io.LimitReader(resp.Body, adjuntoLimite))
		resp.Body.Close()
		if err != nil {
			return respuesta{}, fmt.Errorf("holded %s: %w", ruta, err)
		}
		if resp.StatusCode != http.StatusTooManyRequests {
			return respuesta{resp.StatusCode, cuerpo}, nil
		}
		if intento >= maxReintentos {
			return respuesta{}, fmt.Errorf("holded %s: HTTP 429 tras %d reintentos", ruta, maxReintentos)
		}
		espera := esperaReintento
		if segundos, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && segundos > 0 {
			espera = time.Duration(segundos) * time.Second
		}
		time.Sleep(espera)
	}
}

func fatal(estado int) bool {
	return estado == http.StatusUnauthorized || estado == http.StatusForbidden
}

func esPDF(datos []byte) bool { return bytes.HasPrefix(datos, []byte("%PDF")) }

func decodificarPDF(datos []byte) []byte {
	if esPDF(datos) {
		return datos
	}
	var envoltorio struct {
		Data string `json:"data"`
	}
	texto := bytes.TrimSpace(datos)
	if len(texto) > 0 && texto[0] == '{' && json.Unmarshal(texto, &envoltorio) == nil {
		texto = []byte(envoltorio.Data)
	}
	for _, codificacion := range []func([]byte) ([]byte, bool){decodificarBase64Std, decodificarBase64URL} {
		if decodificado, ok := codificacion(texto); ok && esPDF(decodificado) {
			return decodificado
		}
	}
	return nil
}

// obtenerPDF devuelve el PDF de un recurso; nil con motivo si la API no lo da o no es un PDF.
func (c Cliente) obtenerPDF(ruta string) ([]byte, string, error) {
	resp, err := c.obtener(ruta, "application/pdf")
	if err != nil {
		return nil, "", err
	}
	if fatal(resp.estado) {
		return nil, "", fmt.Errorf("holded %s: HTTP %d (comprobar la clave de la API y sus permisos)", ruta, resp.estado)
	}
	if resp.estado != http.StatusOK {
		return nil, fmt.Sprintf("HTTP %d", resp.estado), nil
	}
	if pdf := decodificarPDF(resp.cuerpo); pdf != nil {
		return pdf, "", nil
	}
	return nil, "la respuesta no es un PDF", nil
}

func leerInventarioAdjuntos(root string) ([]FilaAdjunto, error) {
	var inv inventarioAdjuntos
	ruta := filepath.Join(root, filepath.FromSlash(InventarioAdjuntos))
	if _, err := os.Stat(ruta); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err := readFile(ruta, &inv); err != nil {
		return nil, err
	}
	return inv.Adjuntos, nil
}

func escribirInventarioAdjuntos(root string, filas []FilaAdjunto) error {
	slices.SortFunc(filas, func(a, b FilaAdjunto) int { return strings.Compare(a.Ruta, b.Ruta) })
	datos, err := encode(inventarioAdjuntos{1, origenAdjuntos, filas})
	if err != nil {
		return err
	}
	ruta := filepath.Join(root, filepath.FromSlash(InventarioAdjuntos))
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	return os.WriteFile(ruta, datos, 0o644)
}

func rutaAdjunto(tipo, id string) string {
	return CarpetaAdjuntos + "/" + tipo + "/" + id + ".pdf"
}

// bajar baja el PDF de cada documento que no lo tenga ya, hasta maximo ficheros nuevos (0 = sin tope), y actualiza
// inventarios/adjuntos-holded.json.
func bajar(root, hoy string, c *Cliente, documentos []DocumentoAdjunto, maximo int) (resumen string, nuevos int, err error) {
	filas, err := leerInventarioAdjuntos(root)
	if err != nil {
		return "", 0, err
	}
	conocidos := map[string]bool{}
	for _, fila := range filas {
		conocidos[fila.Ruta] = true
	}
	var fallos []string
	existentes := 0
	defer func() {
		if nuevos > 0 {
			if errEscritura := escribirInventarioAdjuntos(root, filas); errEscritura != nil && err == nil {
				err = errEscritura
			}
		}
		if err == nil {
			resumen = fmt.Sprintf("Adjuntos de Holded: %d nuevos, %d ya bajados, %d fallos.", nuevos, existentes, len(fallos))
			for _, fallo := range fallos {
				resumen += "\n  " + fallo
			}
		}
	}()
	registrar := func(doc DocumentoAdjunto, ruta string, datos []byte) {
		filas = append(filas, FilaAdjunto{doc.ID, doc.Tipo, doc.Numero, doc.Contraparte, "", ruta,
			archivos.DigestBytes(datos), int64(len(datos)), hoy})
		conocidos[ruta] = true
	}
	primera := true
	pausar := func() {
		if !primera {
			time.Sleep(pausaEntreDescargas)
		}
		primera = false
	}
	for _, doc := range documentos {
		if maximo > 0 && nuevos >= maximo {
			break
		}
		principal := rutaAdjunto(doc.Tipo, doc.ID)
		absoluta := filepath.Join(root, filepath.FromSlash(principal))
		if datos, errLectura := os.ReadFile(absoluta); errLectura == nil {
			existentes++
			if !conocidos[principal] {
				registrar(doc, principal, datos)
				nuevos++
			}
			continue
		}
		etiqueta := fmt.Sprintf("%s %s (%s)", doc.Tipo, doc.ID, doc.Numero)
		pausar()
		datos, motivo, errPDF := c.obtenerPDF("/" + doc.Ruta + "/" + url.PathEscape(doc.ID) + "/pdf")
		if errPDF != nil {
			return "", nuevos, errPDF
		}
		if datos == nil {
			fallos = append(fallos, etiqueta+": "+motivo)
			continue
		}
		if err := archivos.CrearNuevo(filepath.Join(root, filepath.FromSlash(principal)), datos); err != nil {
			return "", nuevos, err
		}
		registrar(doc, principal, datos)
		nuevos++
	}
	return "", nuevos, nil
}

func decodificarBase64Std(texto []byte) ([]byte, bool) {
	return decodificarBase64(texto, base64.StdEncoding)
}

func decodificarBase64URL(texto []byte) ([]byte, bool) {
	return decodificarBase64(texto, base64.URLEncoding)
}

func decodificarBase64(texto []byte, codificacion *base64.Encoding) ([]byte, bool) {
	limpio := strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' || r == ' ' {
			return -1
		}
		return r
	}, string(texto))
	datos, err := codificacion.DecodeString(limpio)
	return datos, err == nil
}
