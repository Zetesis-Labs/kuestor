package lroeapi

import (
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

var ErrOrigenDesfasado = errors.New("la anotación del LROE cambió desde la revisión")

// PrepararAnulacionGastos forma la semilla de pruebas y la petición AN0 de una factura vigente del 2.1.
func PrepararAnulacionGastos(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio, clave, nota, huella string, destinos ...string) (semilla, anulacion *Expediente, err error) {
	if len(destinos) > 1 {
		return nil, nil, fmt.Errorf("solo se admite un destino de traslado")
	}
	destino := ""
	if len(destinos) == 1 {
		destino = destinos[0]
	}
	nota = strings.TrimSpace(nota)
	if !safeName.MatchString(nombre) {
		return nil, nil, fmt.Errorf("nombre %q: letras minúsculas, cifras y guiones", nombre)
	}
	if !anyo.MatchString(ejercicio) {
		return nil, nil, fmt.Errorf("ejercicio %q: cuatro cifras", ejercicio)
	}
	if nota == "" {
		return nil, nil, fmt.Errorf("indica el motivo de la anulación")
	}
	if huella == "" {
		return nil, nil, fmt.Errorf("falta la huella de la factura revisada")
	}
	folder, ok := latest(root)
	if !ok {
		return nil, nil, fmt.Errorf("no hay ninguna consulta del LROE guardada: sincroniza antes")
	}
	paginas, err := paginasEn(folder, ejercicio, lroe.Gastos.Codigo)
	if err != nil {
		return nil, nil, err
	}
	for i, data := range paginas {
		var consulta struct {
			Cabecera struct {
				Modelo      string
				Subcapitulo string
				Operacion   string
				Ejercicio   string
				Obligado    struct{ NIF string } `xml:"ObligadoTributario"`
			}
		}
		if err := xml.Unmarshal(data, &consulta); err != nil {
			return nil, nil, err
		}
		c := consulta.Cabecera
		if c.Modelo != "140" || c.Subcapitulo != lroe.Gastos.Codigo || c.Operacion != "C00" || c.Ejercicio != ejercicio || c.Obligado.NIF != obligado.NIF {
			return nil, nil, fmt.Errorf("página %d: la consulta no corresponde al obligado, ejercicio y subcapítulo solicitados", i+1)
		}
	}
	anotados, err := gastosEn(folder, ejercicio)
	if err != nil {
		return nil, nil, err
	}
	var gasto *lroe.GastoRecibido
	for i := range anotados {
		if anotados[i].Clave == clave {
			if gasto != nil {
				return nil, nil, fmt.Errorf("la consulta repite la factura %s", clave)
			}
			gasto = &anotados[i]
		}
	}
	if gasto == nil {
		return nil, nil, fmt.Errorf("%s no está entre las facturas recibidas del libro", clave)
	}
	if !lroe.Reescribible(gasto.Estado) {
		return nil, nil, fmt.Errorf("%s no está en vigor en el LROE: estado %s", clave, gasto.Estado)
	}
	if lroe.HuellaGastoRecibido(*gasto) != huella {
		return nil, nil, ErrOrigenDesfasado
	}
	if gasto.Ejercicio() != ejercicio {
		return nil, nil, fmt.Errorf("%s es del ejercicio %s y no del %s", clave, gasto.Ejercicio(), ejercicio)
	}
	base := archivos.Relative(root, folder)
	if err := recuperarParcialesAnulacion(root, momento, nombre, obligado, ejercicio, *gasto, base, nota, huella, destino); err != nil {
		return nil, nil, err
	}
	expedientes, err := Expedientes(root)
	if err != nil {
		return nil, nil, err
	}
	var anterior, semillaAnterior *Expediente
	for _, e := range expedientes {
		if e.Subcapitulo == lroe.Gastos.Codigo && e.Operacion == lroe.Anulacion && e.Ejercicio == ejercicio && e.Obligado.NIF == obligado.NIF && len(e.Registros) == 1 && e.Registros[0].Clave == clave && e.Estado != "retirado" {
			anterior = e
			break
		}
		if e.Subcapitulo == lroe.Gastos.Codigo && e.Operacion == lroe.Alta && e.SoloPruebas && e.Nombre == nombre+"-semilla" && e.Ejercicio == ejercicio && e.Obligado.NIF == obligado.NIF && len(e.Registros) == 1 && e.Registros[0].Clave == clave && e.Estado != "retirado" {
			semillaAnterior = e
		}
	}
	if anterior != nil {
		if anterior.Nombre != nombre || anterior.Motivo != nota || anterior.HuellaOrigen != huella || anterior.Base != base || anterior.TrasladoDestino != destino {
			return nil, nil, fmt.Errorf("ya existe una anulación de %s en %s", clave, anterior.Carpeta())
		}
		momentoAnterior, err := time.Parse(time.RFC3339, anterior.Momento)
		if err != nil {
			return nil, nil, err
		}
		origen := CarpetaEnvios + "/" + momentoAnterior.Add(-time.Second).Format("2006-01-02T150405") + "-" + nombre + "-semilla"
		semilla, err := LeerExpediente(root, origen)
		if err != nil {
			return nil, nil, err
		}
		return semilla, anterior, nil
	}
	if semillaAnterior != nil {
		if semillaAnterior.Base != base || semillaAnterior.HuellaOrigen != huella {
			return nil, nil, fmt.Errorf("la semilla existente de %s pertenece a otra revisión", clave)
		}
		momento, err = time.Parse(time.RFC3339, semillaAnterior.Momento)
		if err != nil {
			return nil, nil, err
		}
	}
	semilla, err = prepararFacturaAnulacion(root, momento, nombre+"-semilla", obligado, ejercicio, *gasto, base, "", huella, lroe.Alta, true)
	if err != nil {
		return nil, nil, err
	}
	anulacion, err = prepararFacturaAnulacion(root, momento.Add(time.Second), nombre, obligado, ejercicio, *gasto, base, nota, huella, lroe.Anulacion, false, destino)
	if err != nil {
		return nil, nil, err
	}
	return semilla, anulacion, nil
}

func recuperarParcialesAnulacion(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio string, gasto lroe.GastoRecibido, base, motivo, huella, destino string) error {
	entries, err := os.ReadDir(filepath.Join(root, CarpetaEnvios))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, operacion := range []string{lroe.Alta, lroe.Anulacion} {
		sufijo := "-" + nombre
		if operacion == lroe.Alta {
			sufijo += "-semilla"
		}
		for _, entry := range entries {
			if !entry.IsDir() || !strings.HasSuffix(entry.Name(), sufijo) {
				continue
			}
			carpeta := filepath.Join(root, CarpetaEnvios, entry.Name())
			if _, err := os.Stat(filepath.Join(carpeta, expedienteFile)); err == nil {
				continue
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
			fecha := strings.TrimSuffix(entry.Name(), sufijo)
			instante, err := time.ParseInLocation(sello, fecha, momento.Location())
			if err != nil {
				return fmt.Errorf("carpeta parcial %s: %w", entry.Name(), err)
			}
			if operacion == lroe.Anulacion {
				semilla := CarpetaEnvios + "/" + instante.Add(-time.Second).Format(sello) + "-" + nombre + "-semilla"
				previa, err := LeerExpediente(root, semilla)
				if err != nil || previa.HuellaOrigen != huella || previa.Base != base {
					return fmt.Errorf("la anulación parcial %s no tiene semilla coincidente", entry.Name())
				}
			}
			link := ""
			if operacion == lroe.Anulacion {
				link = destino
			}
			_, err = prepararFacturaAnulacion(root, instante, strings.TrimPrefix(sufijo, "-"), obligado, ejercicio, gasto, base, motivoSiAnula(motivo, operacion), huella, operacion, operacion == lroe.Alta, link)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func motivoSiAnula(motivo, operacion string) string {
	if operacion == lroe.Anulacion {
		return motivo
	}
	return ""
}

func prepararFacturaAnulacion(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio string, gasto lroe.GastoRecibido, base, motivo, huella, operacion string, soloPruebas bool, destinos ...string) (*Expediente, error) {
	destino := ""
	if len(destinos) > 0 {
		destino = destinos[0]
	}
	var request []byte
	var err error
	esquema := lroe.EsquemaAnulacionGastosConFactura
	if operacion == lroe.Alta {
		request, _, err = lroe.EscribirGastosConFactura(obligado, ejercicio, operacion, []lroe.GastoRecibido{gasto}, nil)
		esquema = lroe.EsquemaAltaGastosConFactura
	} else {
		request, err = lroe.AnularGastosConFactura(obligado, ejercicio, []lroe.GastoRecibido{gasto})
	}
	if err != nil {
		return nil, err
	}
	if err := ValidarXSD(request, esquema); err != nil {
		return nil, err
	}
	e := &Expediente{Version: 1, Nombre: nombre, Momento: momento.Format(time.RFC3339), Obligado: obligado,
		Subcapitulo: lroe.Gastos.Codigo, Operacion: operacion, Ejercicio: ejercicio, Esquema: esquema, Peticion: peticionFile,
		Base: base, Motivo: motivo, HuellaOrigen: huella, TrasladoDestino: destino, SoloPruebas: soloPruebas, Estado: "preparado", Criterio: CriterioEnvios,
		Registros: []Registro{{Clave: gasto.Clave, Titulo: gasto.Titulo()}},
		carpeta:   CarpetaEnvios + "/" + momento.Format("2006-01-02T150405") + "-" + nombre}
	target := filepath.Join(root, filepath.FromSlash(e.carpeta))
	if _, err := os.Stat(target); err == nil {
		ficha, fichaErr := LeerExpediente(root, e.carpeta)
		if fichaErr == nil {
			if ficha.PeticionSHA256 != archivos.DigestBytes(request) || ficha.Esquema != esquema || ficha.HuellaOrigen != huella || ficha.Motivo != motivo || ficha.Base != base || ficha.SoloPruebas != soloPruebas || ficha.Operacion != operacion || ficha.TrasladoDestino != destino {
				return nil, fmt.Errorf("ya existe %s con otra petición o revisión", e.carpeta)
			}
			return ficha, nil
		}
		if !errors.Is(fichaErr, os.ErrNotExist) {
			return nil, fichaErr
		}
		guardada, readErr := os.ReadFile(filepath.Join(target, peticionFile))
		switch {
		case readErr == nil && archivos.DigestBytes(guardada) != archivos.DigestBytes(request):
			return nil, fmt.Errorf("ya existe %s con otra petición", e.carpeta)
		case readErr == nil:
			e.PeticionSHA256 = archivos.DigestBytes(request)
			if err := archivos.CrearJSON(filepath.Join(target, expedienteFile), e); err != nil {
				return nil, err
			}
			return e, nil
		case errors.Is(readErr, os.ErrNotExist):
			entries, err := os.ReadDir(target)
			if err != nil {
				return nil, err
			}
			if len(entries) != 0 {
				return nil, fmt.Errorf("ya existe %s sin una petición", e.carpeta)
			}
			if err := crear(root, e, request); err != nil {
				return nil, err
			}
			return e, nil
		default:
			return nil, readErr
		}
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return nil, err
	}
	if err := crear(root, e, request); err != nil {
		return nil, err
	}
	return e, nil
}
