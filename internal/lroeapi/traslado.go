package lroeapi

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// PrepararTrasladoGasto prepara la semilla del origen, su AN0 y el A00 del ejercicio destino sin enviarlos.
func PrepararTrasladoGasto(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicioOrigen, clave, recepcionDestino, nota, huella string) (semilla, anulacion, alta *Expediente, err error) {
	nota = strings.TrimSpace(nota)
	if !safeName.MatchString(nombre) || !safeName.MatchString(nombre+"-origen") || !safeName.MatchString(nombre+"-destino") || !safeName.MatchString(nombre+"-origen-semilla") {
		return nil, nil, nil, fmt.Errorf("nombre %q: letras minúsculas, cifras y guiones, hasta 46 caracteres", nombre)
	}
	if nota == "" || huella == "" {
		return nil, nil, nil, fmt.Errorf("indica motivo y huella de la factura revisada")
	}
	origen, err := buscarAnulacionTraslado(root, nombre)
	if err != nil {
		return nil, nil, nil, err
	}
	var folder string
	if origen != nil {
		folder = filepath.Join(root, filepath.FromSlash(origen.Base))
	} else {
		var ok bool
		folder, ok = latest(root)
		if !ok {
			return nil, nil, nil, fmt.Errorf("no hay consulta del LROE guardada: sincroniza antes")
		}
	}
	gastos, err := gastosEn(folder, ejercicioOrigen)
	if err != nil {
		return nil, nil, nil, err
	}
	var gasto *lroe.GastoRecibido
	for i := range gastos {
		if gastos[i].Clave == clave {
			if gasto != nil {
				return nil, nil, nil, fmt.Errorf("la consulta repite la factura %s", clave)
			}
			gasto = &gastos[i]
		}
	}
	if gasto == nil {
		return nil, nil, nil, fmt.Errorf("%s no está en la consulta de origen", clave)
	}
	if !lroe.Reescribible(gasto.Estado) || lroe.HuellaGastoRecibido(*gasto) != huella {
		return nil, nil, nil, ErrOrigenDesfasado
	}
	ejercicioDestino := recepcionDestino
	if len(recepcionDestino) >= 4 {
		ejercicioDestino = recepcionDestino[:4]
	}
	peticion, err := lroe.EscribirAltaTrasladoGasto(obligado, ejercicioDestino, *gasto, recepcionDestino)
	if err != nil {
		return nil, nil, nil, err
	}
	if err := ValidarXSD(peticion, lroe.EsquemaAltaGastosConFactura); err != nil {
		return nil, nil, nil, err
	}
	if origen == nil {
		momento, err = momentoTrasladoPendiente(root, nombre, momento)
		if err != nil {
			return nil, nil, nil, err
		}
		destino := CarpetaEnvios + "/" + momento.Add(2*time.Second).Format(sello) + "-" + nombre + "-destino"
		semilla, anulacion, err = PrepararAnulacionGastos(root, momento, nombre+"-origen", obligado, ejercicioOrigen, clave, nota, huella, destino)
		if err != nil {
			return nil, nil, nil, err
		}
	} else {
		anulacion = origen
		if anulacion.Ejercicio != ejercicioOrigen || anulacion.Obligado.NIF != obligado.NIF || anulacion.Motivo != nota || anulacion.HuellaOrigen != huella || len(anulacion.Registros) != 1 || anulacion.Registros[0].Clave != clave || anulacion.Estado == "retirado" {
			return nil, nil, nil, fmt.Errorf("la anulación de origen existente no corresponde a este traslado")
		}
		instante, err := time.Parse(time.RFC3339, anulacion.Momento)
		if err != nil {
			return nil, nil, nil, err
		}
		ruta := CarpetaEnvios + "/" + instante.Add(-time.Second).Format(sello) + "-" + nombre + "-origen-semilla"
		semilla, err = LeerExpediente(root, ruta)
		if err != nil {
			return nil, nil, nil, err
		}
	}
	instante, err := time.Parse(time.RFC3339, anulacion.Momento)
	if err != nil {
		return nil, nil, nil, err
	}
	alta, err = prepararAltaTraslado(root, instante.Add(time.Second), nombre+"-destino", obligado, ejercicioDestino, *gasto, recepcionDestino, nota, huella, anulacion.Carpeta(), peticion)
	if err != nil {
		return nil, nil, nil, err
	}
	if anulacion.TrasladoDestino != alta.Carpeta() {
		return nil, nil, nil, fmt.Errorf("el vínculo inmutable del traslado no corresponde al alta destino")
	}
	return semilla, anulacion, alta, nil
}

func momentoTrasladoPendiente(root, nombre string, propuesto time.Time) (time.Time, error) {
	entries, err := os.ReadDir(filepath.Join(root, CarpetaEnvios))
	if errors.Is(err, os.ErrNotExist) {
		return propuesto, nil
	}
	if err != nil {
		return time.Time{}, err
	}
	var encontrado *time.Time
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		base := strings.TrimSuffix(entry.Name(), "-"+nombre+"-origen-semilla")
		delta := time.Duration(0)
		if base == entry.Name() {
			base = strings.TrimSuffix(entry.Name(), "-"+nombre+"-origen")
			delta = -time.Second
		}
		if base == entry.Name() {
			continue
		}
		instante, err := time.ParseInLocation(sello, base, propuesto.Location())
		if err != nil {
			return time.Time{}, err
		}
		instante = instante.Add(delta)
		if encontrado != nil && !encontrado.Equal(instante) {
			return time.Time{}, fmt.Errorf("el traslado %s tiene momentos incompatibles", nombre)
		}
		encontrado = &instante
	}
	if encontrado != nil {
		return *encontrado, nil
	}
	return propuesto, nil
}

func buscarAnulacionTraslado(root, nombre string) (*Expediente, error) {
	entries, err := os.ReadDir(filepath.Join(root, CarpetaEnvios))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var encontrada *Expediente
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasSuffix(entry.Name(), "-"+nombre+"-origen") {
			continue
		}
		e, err := LeerExpediente(root, CarpetaEnvios+"/"+entry.Name())
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if e.Subcapitulo != lroe.Gastos.Codigo || e.Operacion != lroe.Anulacion || e.Nombre != nombre+"-origen" {
			return nil, fmt.Errorf("%s ocupa el nombre del traslado", e.Carpeta())
		}
		if encontrada != nil {
			return nil, fmt.Errorf("hay más de una anulación de origen para %s", nombre)
		}
		encontrada = e
	}
	return encontrada, nil
}

// ComprobarTrasladoDestino consulta ambos libros y exige que el origen esté Anulado y el destino libre antes del A00 real.
func ComprobarTrasladoDestino(root string, alta *Expediente, consulta Envio) error {
	if alta.TrasladoOrigen == "" {
		return fmt.Errorf("el alta no pertenece a un traslado")
	}
	anulacion, err := LeerExpediente(root, alta.TrasladoOrigen)
	if err != nil {
		return err
	}
	if anulacion.Subcapitulo != lroe.Gastos.Codigo || anulacion.Operacion != lroe.Anulacion || anulacion.TrasladoDestino != alta.Carpeta() || anulacion.Obligado.NIF != alta.Obligado.NIF || len(anulacion.Registros) != 1 || len(alta.Registros) != 1 || anulacion.Registros[0].Clave != alta.Registros[0].Clave || anulacion.Ejercicio == alta.Ejercicio {
		return fmt.Errorf("el alta no corresponde a la anulación de origen")
	}
	aceptado := anulacion.Estado == "confirmado_por_consulta" && anulacion.Conciliacion != nil && anulacion.Conciliacion.PeticionSHA256 == anulacion.PeticionSHA256 && len(anulacion.Conciliacion.Discrepancias) == 0 || anulacion.Estado == "enviado" && anulacion.Real != nil && anulacion.Real.PeticionSHA256 == anulacion.PeticionSHA256 && anulacion.Real.Verificacion != nil && len(anulacion.Real.Verificacion.Discrepancias) == 0
	if !aceptado {
		return fmt.Errorf("el origen debe estar Anulado y verificado antes de enviar el alta destino")
	}
	origenPages, err := consultar(consulta, alta.Obligado, lroe.Gastos, anulacion.Ejercicio, time.Time{})
	if err != nil {
		return err
	}
	origenDatos, err := validarPaginasTraslado(anulacion, origenPages)
	if err != nil {
		return err
	}
	peticionAN0, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(anulacion.Carpeta()), peticionFile))
	if err != nil {
		return err
	}
	if archivos.DigestBytes(peticionAN0) != anulacion.PeticionSHA256 {
		return fmt.Errorf("la petición AN0 del origen cambió")
	}
	anotadosOrigen, err := lroe.LeerGastosRecibidos(origenDatos...)
	if err != nil {
		return err
	}
	diferencias, err := lroe.VerificarGastosConFactura(peticionAN0, anotadosOrigen)
	if err != nil {
		return err
	}
	if len(diferencias) != 0 {
		return fmt.Errorf("el origen aún no figura Anulado: %s", describirDiscrepancias(diferencias))
	}
	return comprobarDestinoLibre(alta, consulta)
}

// ComprobarTrasladoOrigen verifica que existe el alta enlazada y que el ejercicio destino está libre antes del AN0 real.
func ComprobarTrasladoOrigen(root string, anulacion *Expediente, consulta Envio) error {
	if anulacion.TrasladoDestino == "" || anulacion.Operacion != lroe.Anulacion || anulacion.Subcapitulo != lroe.Gastos.Codigo {
		return fmt.Errorf("el expediente no es una anulación de traslado")
	}
	alta, err := LeerExpediente(root, anulacion.TrasladoDestino)
	if err != nil {
		return err
	}
	if alta.TrasladoOrigen != anulacion.Carpeta() || alta.Operacion != lroe.Alta || alta.Subcapitulo != lroe.Gastos.Codigo || alta.SoloPruebas || alta.Obligado.NIF != anulacion.Obligado.NIF || alta.Ejercicio == anulacion.Ejercicio || len(alta.Registros) != 1 || len(anulacion.Registros) != 1 || alta.Registros[0].Clave != anulacion.Registros[0].Clave {
		return fmt.Errorf("el alta destino no corresponde a la anulación de origen")
	}
	peticion, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(alta.Carpeta()), peticionFile))
	if err != nil {
		return err
	}
	if alta.PeticionSHA256 == "" || archivos.DigestBytes(peticion) != alta.PeticionSHA256 {
		return fmt.Errorf("la petición de alta destino cambió")
	}
	return comprobarDestinoLibre(alta, consulta)
}

func comprobarDestinoLibre(alta *Expediente, consulta Envio) error {
	destinoPages, err := consultar(consulta, alta.Obligado, lroe.Gastos, alta.Ejercicio, time.Time{})
	if err != nil {
		return err
	}
	destinoDatos, err := validarPaginasTraslado(alta, destinoPages)
	if err != nil {
		return err
	}
	anotadosDestino, err := lroe.LeerGastosRecibidos(destinoDatos...)
	if err != nil {
		return err
	}
	for _, g := range anotadosDestino {
		if g.Clave == alta.Registros[0].Clave {
			return fmt.Errorf("%s ya consta en el ejercicio destino %s", g.Clave, alta.Ejercicio)
		}
	}
	return nil
}

func validarPaginasTraslado(e *Expediente, pages []page) ([][]byte, error) {
	registros := 0
	for _, p := range pages {
		registros += p.Registros
	}
	data := make([][]byte, len(pages))
	for i, p := range pages {
		if err := e.validarPaginaConciliada(p.data, i+1, len(pages), registros); err != nil {
			return nil, err
		}
		data[i] = p.data
	}
	return data, nil
}

func prepararAltaTraslado(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio string, gasto lroe.GastoRecibido, recepcion, nota, huella, origen string, request []byte) (*Expediente, error) {
	e := &Expediente{Version: 1, Nombre: nombre, Momento: momento.Format(time.RFC3339), Obligado: obligado, Subcapitulo: lroe.Gastos.Codigo, Operacion: lroe.Alta, Ejercicio: ejercicio, Esquema: lroe.EsquemaAltaGastosConFactura, Peticion: peticionFile, Motivo: nota, HuellaOrigen: huella, TrasladoOrigen: origen, Estado: "preparado", Criterio: CriterioEnvios, Registros: []Registro{{Clave: gasto.Clave, Titulo: gasto.Titulo(), Cambios: []lroe.Cambio{{Campo: "FechaRecepcion", Antes: gasto.Factura().Recepcion, Despues: recepcion}}}}, carpeta: CarpetaEnvios + "/" + momento.Format(sello) + "-" + nombre}
	target := filepath.Join(root, filepath.FromSlash(e.carpeta))
	if _, err := os.Stat(target); err == nil {
		guardado, err := LeerExpediente(root, e.carpeta)
		if err == nil {
			if guardado.PeticionSHA256 != archivos.DigestBytes(request) || guardado.TrasladoOrigen != origen || guardado.Motivo != nota || guardado.HuellaOrigen != huella {
				return nil, fmt.Errorf("ya existe %s con otro traslado", e.carpeta)
			}
			return guardado, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		original, err := os.ReadFile(filepath.Join(target, peticionFile))
		if err == nil {
			if archivos.DigestBytes(original) != archivos.DigestBytes(request) {
				return nil, fmt.Errorf("ya existe %s con otra petición", e.carpeta)
			}
			e.PeticionSHA256 = archivos.DigestBytes(request)
			return e, archivos.CrearJSON(filepath.Join(target, expedienteFile), e)
		}
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		entries, err := os.ReadDir(target)
		if err != nil {
			return nil, err
		}
		if len(entries) > 0 {
			return nil, fmt.Errorf("ya existe %s sin petición", e.carpeta)
		}
	} else if err := os.MkdirAll(target, 0o700); err != nil {
		return nil, err
	}
	if err := crear(root, e, request); err != nil {
		return nil, err
	}
	return e, nil
}
