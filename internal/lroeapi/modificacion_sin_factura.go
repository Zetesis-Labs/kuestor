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

// GastoSinFacturaRevisado es una anotación del 2.2 con la huella que fija la revisión del titular.
type GastoSinFacturaRevisado struct {
	Clave  string               `json:"clave"`
	Huella string               `json:"huella"`
	Estado string               `json:"estado"`
	Gasto  lroe.GastoSinFactura `json:"gasto"`
}

// RevisionGastosSinFactura es la última consulta guardada del ejercicio y sus gastos del 2.2.
type RevisionGastosSinFactura struct {
	Ejercicio string                    `json:"ejercicio"`
	Consulta  string                    `json:"consulta"`
	Gastos    []GastoSinFacturaRevisado `json:"gastos"`
	nif       string
}

func comprobarVigentesSinFactura(root string, e *Expediente, consulta Envio) error {
	baseFolder := filepath.Join(root, filepath.FromSlash(e.Base))
	basePaginas, err := paginasEn(baseFolder, e.Ejercicio, lroe.GastosSinFactura.Codigo)
	if err != nil {
		return err
	}
	base, err := lroe.LeerGastosSinFacturaConsultados(basePaginas...)
	if err != nil {
		return err
	}
	pages, err := consultar(consulta, e.Obligado, lroe.GastosSinFactura, e.Ejercicio, time.Time{})
	if err != nil {
		return err
	}
	var datos [][]byte
	for _, p := range pages {
		var cabecera struct {
			Cabecera struct {
				Modelo      string
				Subcapitulo string
				Operacion   string
				Ejercicio   string
				Obligado    struct{ NIF string } `xml:"ObligadoTributario"`
			}
		}
		if err := xml.Unmarshal(p.data, &cabecera); err != nil {
			return err
		}
		c := cabecera.Cabecera
		if c.Modelo != "140" || c.Subcapitulo != "2.2" || c.Operacion != "C00" || c.Ejercicio != e.Ejercicio || c.Obligado.NIF != e.Obligado.NIF {
			return fmt.Errorf("la consulta actual del 2.2 no corresponde al obligado y ejercicio del expediente")
		}
		datos = append(datos, p.data)
	}
	var control *lroe.GastoConsultadoSinFactura
	for i := range base {
		for _, r := range e.Registros {
			if base[i].Clave == r.Clave {
				control = &base[i]
			}
		}
	}
	if control == nil {
		return fmt.Errorf("la consulta base no contiene el gasto del expediente")
	}
	peticionControl, err := lroe.EscribirGastoSinFacturaConsultado(e.Obligado, e.Ejercicio, lroe.Alta, *control, "")
	if err != nil {
		return err
	}
	if _, err := lroe.VerificarGastosSinFactura(peticionControl, datos...); err != nil {
		return err
	}
	ahora, err := lroe.LeerGastosSinFacturaConsultados(datos...)
	if err != nil {
		return err
	}
	antes := map[string]lroe.GastoConsultadoSinFactura{}
	despues := map[string]lroe.GastoConsultadoSinFactura{}
	for _, g := range base {
		antes[g.Clave] = g
	}
	for _, g := range ahora {
		despues[g.Clave] = g
	}
	for _, r := range e.Registros {
		a, okA := antes[r.Clave]
		d, okD := despues[r.Clave]
		if !okA || !okD || a.Huella != d.Huella {
			return fmt.Errorf("el gasto %s cambió en el LROE desde que se preparó el expediente; prepara otro", r.Clave)
		}
	}
	return nil
}

// RevisarGastosSinFactura lee todos los registros del 2.2 de la última consulta y comprueba sus páginas.
func RevisarGastosSinFactura(root, ejercicio string) (RevisionGastosSinFactura, error) {
	if !anyo.MatchString(ejercicio) {
		return RevisionGastosSinFactura{}, fmt.Errorf("ejercicio %q: cuatro cifras", ejercicio)
	}
	folder, ok := latest(root)
	if !ok {
		return RevisionGastosSinFactura{}, fmt.Errorf("no hay ninguna consulta del LROE guardada: sincroniza antes")
	}
	paginas, err := paginasEn(folder, ejercicio, lroe.GastosSinFactura.Codigo)
	if err != nil {
		return RevisionGastosSinFactura{}, err
	}
	revision := RevisionGastosSinFactura{Ejercicio: ejercicio, Consulta: archivos.Relative(root, folder), Gastos: []GastoSinFacturaRevisado{}}
	total := -1
	for i, data := range paginas {
		var consulta struct {
			Cabecera struct {
				Modelo      string
				Capitulo    string
				Subcapitulo string
				Operacion   string
				Ejercicio   string
				Obligado    struct{ NIF string } `xml:"ObligadoTributario"`
			}
			Resultado struct {
				Existen string `xml:"ExistenRegistros"`
			} `xml:"ResultadoConsulta"`
		}
		if err := xml.Unmarshal(data, &consulta); err != nil {
			return RevisionGastosSinFactura{}, err
		}
		c := consulta.Cabecera
		if c.Modelo != "140" || c.Capitulo != "2" || c.Subcapitulo != "2.2" || c.Operacion != "C00" || c.Ejercicio != ejercicio || c.Obligado.NIF == "" || revision.nif != "" && revision.nif != c.Obligado.NIF {
			return RevisionGastosSinFactura{}, fmt.Errorf("página %d: la consulta no corresponde al obligado, ejercicio y subcapítulo del 2.2", i+1)
		}
		revision.nif = c.Obligado.NIF
		pagina, filas, err := lroe.Leer(lroe.GastosSinFactura, data)
		if err != nil {
			return RevisionGastosSinFactura{}, err
		}
		paginaGastos, err := lroe.LeerGastosSinFacturaConsultados(data)
		if err != nil {
			return RevisionGastosSinFactura{}, err
		}
		if len(paginaGastos) != len(filas) {
			return RevisionGastosSinFactura{}, fmt.Errorf("página %d: la consulta niega los registros que contiene", i+1)
		}
		if pagina.Numero != i+1 || pagina.Mas != (i+1 < len(paginas)) || pagina.Total != len(paginas) && !(len(paginas) == 1 && consulta.Resultado.Existen == "N" && len(filas) == 0) {
			return RevisionGastosSinFactura{}, fmt.Errorf("página %d: consulta incompleta o desordenada", i+1)
		}
		if consulta.Resultado.Existen != "S" && consulta.Resultado.Existen != "N" {
			return RevisionGastosSinFactura{}, fmt.Errorf("página %d: ExistenRegistros inválido", i+1)
		}
		if consulta.Resultado.Existen == "S" && (pagina.Registros == 0 || len(paginaGastos) == 0) {
			return RevisionGastosSinFactura{}, fmt.Errorf("página %d: total de registros incoherente", i+1)
		}
		if consulta.Resultado.Existen == "N" && (len(paginas) != 1 || len(paginaGastos) != 0) {
			return RevisionGastosSinFactura{}, fmt.Errorf("página %d: consulta niega los registros que contiene", i+1)
		}
		if total >= 0 && pagina.Registros != total {
			return RevisionGastosSinFactura{}, fmt.Errorf("página %d: total de registros incoherente", i+1)
		}
		total = pagina.Registros
	}
	anotados, err := lroe.LeerGastosSinFacturaConsultados(paginas...)
	if err != nil {
		return RevisionGastosSinFactura{}, err
	}
	if total != len(anotados) {
		return RevisionGastosSinFactura{}, fmt.Errorf("la consulta declara %d registros y contiene %d", total, len(anotados))
	}
	for _, g := range anotados {
		revision.Gastos = append(revision.Gastos, GastoSinFacturaRevisado{Clave: g.Clave, Huella: g.Huella, Estado: g.Estado, Gasto: g.Gasto})
	}
	return revision, nil
}

// PrepararModificacionSinFactura conserva una semilla A00 de pruebas y una M00 que solo cambia el importe revisado.
func PrepararModificacionSinFactura(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio, clave, importe, nota, huella string) (semilla, modificacion *Expediente, err error) {
	nota = strings.TrimSpace(nota)
	if !safeName.MatchString(nombre) {
		return nil, nil, fmt.Errorf("nombre %q: letras minúsculas, cifras y guiones", nombre)
	}
	if nota == "" {
		return nil, nil, fmt.Errorf("indica el motivo de la modificación")
	}
	if huella == "" {
		return nil, nil, fmt.Errorf("falta la huella del gasto revisado")
	}
	revision, err := RevisarGastosSinFactura(root, ejercicio)
	if err != nil {
		return nil, nil, err
	}
	if revision.nif != obligado.NIF {
		return nil, nil, fmt.Errorf("la consulta del 2.2 no corresponde al obligado %s", obligado.NIF)
	}
	folder := filepath.Join(root, filepath.FromSlash(revision.Consulta))
	paginas, err := paginasEn(folder, ejercicio, lroe.GastosSinFactura.Codigo)
	if err != nil {
		return nil, nil, err
	}
	anotados, err := lroe.LeerGastosSinFacturaConsultados(paginas...)
	if err != nil {
		return nil, nil, err
	}
	var elegido *lroe.GastoConsultadoSinFactura
	for i := range anotados {
		if anotados[i].Clave == clave {
			elegido = &anotados[i]
			break
		}
	}
	if elegido == nil {
		return nil, nil, fmt.Errorf("%s no está entre los gastos sin factura del libro", clave)
	}
	if !lroe.Reescribible(elegido.Estado) {
		return nil, nil, fmt.Errorf("%s no está en vigor en el LROE: %s", clave, elegido.Estado)
	}
	if elegido.Huella != huella {
		return nil, nil, ErrOrigenDesfasado
	}
	if _, err := lroe.EscribirGastoSinFacturaConsultado(obligado, ejercicio, lroe.Modificacion, *elegido, importe); err != nil {
		return nil, nil, err
	}
	if err := recuperarParcialesSinFactura(root, momento, nombre, obligado, ejercicio, *elegido, importe, revision.Consulta, nota, huella, lroe.Modificacion); err != nil {
		return nil, nil, err
	}
	expedientes, err := Expedientes(root)
	if err != nil {
		return nil, nil, err
	}
	var anterior, semillaAnterior *Expediente
	for _, e := range expedientes {
		if e.Subcapitulo != "2.2" || e.Ejercicio != ejercicio || e.Obligado.NIF != obligado.NIF || len(e.Registros) != 1 || e.Registros[0].Clave != clave || e.Estado == "retirado" {
			continue
		}
		if e.Operacion == lroe.Modificacion && e.Base != "" {
			resuelto := e.Estado == "confirmado_por_consulta" || e.Estado == "enviado" && e.Real != nil && e.Real.Verificacion != nil && len(e.Real.Verificacion.Discrepancias) == 0
			if e.HuellaOrigen != huella && resuelto {
				continue
			}
			anterior = e
		}
		if e.Operacion == lroe.Alta && e.SoloPruebas && e.Nombre == nombre+"-semilla" {
			semillaAnterior = e
		}
	}
	if anterior != nil {
		if anterior.Nombre != nombre || anterior.Motivo != nota || anterior.HuellaOrigen != huella || anterior.Base != revision.Consulta || len(anterior.Registros[0].Cambios) != 1 || anterior.Registros[0].Cambios[0].Despues != importe {
			return nil, nil, fmt.Errorf("ya existe una modificación de %s en %s", clave, anterior.Carpeta())
		}
		instante, err := time.Parse(time.RFC3339, anterior.Momento)
		if err != nil {
			return nil, nil, err
		}
		origen := CarpetaEnvios + "/" + instante.Add(-time.Second).Format(sello) + "-" + nombre + "-semilla"
		semilla, err := LeerExpediente(root, origen)
		if err != nil {
			return nil, nil, err
		}
		return semilla, anterior, nil
	}
	if semillaAnterior != nil {
		if semillaAnterior.Base != revision.Consulta || semillaAnterior.HuellaOrigen != huella {
			return nil, nil, fmt.Errorf("la semilla existente de %s pertenece a otra revisión", clave)
		}
		momento, err = time.Parse(time.RFC3339, semillaAnterior.Momento)
		if err != nil {
			return nil, nil, err
		}
	}
	semilla, err = prepararCopiaSinFactura(root, momento, nombre+"-semilla", obligado, ejercicio, *elegido, "", revision.Consulta, "", huella, lroe.Alta, true)
	if err != nil {
		return nil, nil, err
	}
	modificacion, err = prepararCopiaSinFactura(root, momento.Add(time.Second), nombre, obligado, ejercicio, *elegido, importe, revision.Consulta, nota, huella, lroe.Modificacion, false)
	if err != nil {
		return nil, nil, err
	}
	return semilla, modificacion, nil
}

func recuperarParcialesSinFactura(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio string, gasto lroe.GastoConsultadoSinFactura, importe, base, motivo, huella, operacionFinal string) error {
	entries, err := os.ReadDir(filepath.Join(root, CarpetaEnvios))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, operacion := range []string{lroe.Alta, operacionFinal} {
		sufijo := "-" + nombre
		if operacion == lroe.Alta {
			sufijo += "-semilla"
		}
		for _, entry := range entries {
			if !entry.IsDir() || !strings.HasSuffix(entry.Name(), sufijo) {
				continue
			}
			target := filepath.Join(root, CarpetaEnvios, entry.Name())
			if _, err := os.Stat(filepath.Join(target, expedienteFile)); err == nil {
				continue
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
			instante, err := time.ParseInLocation(sello, strings.TrimSuffix(entry.Name(), sufijo), momento.Location())
			if err != nil {
				return fmt.Errorf("carpeta parcial %s: %w", entry.Name(), err)
			}
			if operacion == operacionFinal {
				semilla := CarpetaEnvios + "/" + instante.Add(-time.Second).Format(sello) + "-" + nombre + "-semilla"
				previa, err := LeerExpediente(root, semilla)
				if err != nil || previa.HuellaOrigen != huella || previa.Base != base {
					return fmt.Errorf("la operación parcial %s no tiene semilla coincidente", entry.Name())
				}
			}
			valor, razon := importe, motivo
			if operacion == lroe.Alta {
				valor, razon = "", ""
			} else if operacion == lroe.Anulacion {
				valor = ""
			}
			if _, err := prepararCopiaSinFactura(root, instante, strings.TrimPrefix(sufijo, "-"), obligado, ejercicio, gasto, valor, base, razon, huella, operacion, operacion == lroe.Alta); err != nil {
				return err
			}
		}
	}
	return nil
}

func prepararCopiaSinFactura(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio string, gasto lroe.GastoConsultadoSinFactura, importe, base, motivo, huella, operacion string, soloPruebas bool) (*Expediente, error) {
	var importes map[string]string
	if operacion == lroe.Modificacion {
		importes = map[string]string{gasto.Clave: importe}
	}
	request, err := lroe.EscribirGastosSinFacturaConsultados(obligado, ejercicio, operacion, []lroe.GastoConsultadoSinFactura{gasto}, importes)
	if err != nil {
		return nil, err
	}
	esquema := lroe.EsquemaAltaGastosSinFactura
	if operacion == lroe.Anulacion {
		esquema = lroe.EsquemaAnulacionGastosSinFactura
	}
	if err := ValidarXSD(request, esquema); err != nil {
		return nil, err
	}
	e := &Expediente{Version: 1, Nombre: nombre, Momento: momento.Format(time.RFC3339), Obligado: obligado, Subcapitulo: "2.2", Operacion: operacion, Ejercicio: ejercicio, Esquema: esquema, Peticion: peticionFile, Base: base, Motivo: motivo, HuellaOrigen: huella, SoloPruebas: soloPruebas, Estado: "preparado", Criterio: CriterioEnvios, Registros: []Registro{{Clave: gasto.Clave, Titulo: "Gasto sin factura " + gasto.Gasto.Concepto + " · " + gasto.Gasto.FechaOperacion}}, carpeta: CarpetaEnvios + "/" + momento.Format(sello) + "-" + nombre}
	if operacion == lroe.Modificacion {
		e.Registros[0].Cambios = []lroe.Cambio{{Campo: "ImporteGastoIRPF", Antes: gasto.Gasto.Importe, Despues: importe}}
	}
	target := filepath.Join(root, filepath.FromSlash(e.carpeta))
	if _, err := os.Stat(target); err == nil {
		previo, err := LeerExpediente(root, e.carpeta)
		if err == nil {
			if previo.PeticionSHA256 != archivos.DigestBytes(request) || previo.HuellaOrigen != huella || previo.Base != base || previo.Motivo != motivo || previo.Operacion != operacion {
				return nil, fmt.Errorf("ya existe %s con otra petición o revisión", e.carpeta)
			}
			return previo, nil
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
