package lroeapi

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// SeleccionLote fija una anotación revisada y, para M00 del 2.2, su nuevo importe.
type SeleccionLote struct {
	Clave   string `json:"clave"`
	Huella  string `json:"huella"`
	Importe string `json:"importe,omitempty"`
}

// Reintentables devuelve solo rechazos explícitos e inequívocos del envío real.
func (e *Expediente) Reintentables() []string {
	claves := []string{}
	if e.Real == nil || e.Real.Tipo == tipoSinRespuesta {
		return claves
	}
	for _, r := range e.Registros {
		n, rechazado := 0, false
		for _, resultado := range e.Real.Registros {
			if resultado.ID == r.Clave {
				n++
				rechazado = resultado.Estado == "Incorrecto"
			}
		}
		if n == 1 && rechazado {
			claves = append(claves, r.Clave)
		}
	}
	return claves
}

// PrepararLote valida toda la selección antes de conservar una semilla y una petición conjunta.
func PrepararLote(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio, tipo, nota string, seleccion []SeleccionLote) (*Expediente, *Expediente, error) {
	nota = strings.TrimSpace(nota)
	if !safeName.MatchString(nombre) || len(nombre) > 53 || !anyo.MatchString(ejercicio) || nota == "" || len(seleccion) == 0 || len(seleccion) > 1000 {
		return nil, nil, fmt.Errorf("indica nombre (hasta 53 caracteres), ejercicio, motivo y entre 1 y 1000 registros")
	}
	seleccion = slices.Clone(seleccion)
	slices.SortFunc(seleccion, func(a, b SeleccionLote) int { return strings.Compare(a.Clave, b.Clave) })
	for i, s := range seleccion {
		if s.Clave == "" || s.Huella == "" || i > 0 && s.Clave == seleccion[i-1].Clave {
			return nil, nil, fmt.Errorf("selección vacía, duplicada o sin huella")
		}
		if tipo != "modificacion_2_2" && s.Importe != "" {
			return nil, nil, fmt.Errorf("esta operación no admite importes en la selección")
		}
	}
	operacion, sub, esquema := lroe.Modificacion, lroe.Gastos.Codigo, lroe.EsquemaAltaGastosConFactura
	switch tipo {
	case "ajustes_2_1":
	case "anulacion_2_1":
		operacion, esquema = lroe.Anulacion, lroe.EsquemaAnulacionGastosConFactura
	case "modificacion_2_2":
		sub, esquema = lroe.GastosSinFactura.Codigo, lroe.EsquemaAltaGastosSinFactura
	case "anulacion_2_2":
		sub, operacion, esquema = lroe.GastosSinFactura.Codigo, lroe.Anulacion, lroe.EsquemaAnulacionGastosSinFactura
	default:
		return nil, nil, fmt.Errorf("operación de lote desconocida")
	}
	var semillaXML, peticion []byte
	var registros []Registro
	var base string
	var err error
	if sub == lroe.Gastos.Codigo {
		semillaXML, peticion, registros, base, err = peticionesLote21(root, obligado, ejercicio, tipo, seleccion)
	} else {
		semillaXML, peticion, registros, base, err = peticionesLote22(root, obligado, ejercicio, operacion, seleccion)
	}
	if err != nil {
		return nil, nil, err
	}
	esquemaSemilla := lroe.EsquemaAltaGastosConFactura
	if sub == lroe.GastosSinFactura.Codigo {
		esquemaSemilla = lroe.EsquemaAltaGastosSinFactura
	}
	if err := ValidarXSD(semillaXML, esquemaSemilla); err != nil {
		return nil, nil, err
	}
	if err := ValidarXSD(peticion, esquema); err != nil {
		return nil, nil, err
	}
	huellaJSON, err := json.Marshal(seleccion)
	if err != nil {
		return nil, nil, err
	}
	huella := archivos.DigestBytes(huellaJSON)
	semilla := &Expediente{Version: 1, Nombre: nombre + "-semilla", Momento: momento.Format(time.RFC3339), Obligado: obligado, Subcapitulo: sub, Operacion: lroe.Alta, Ejercicio: ejercicio, Esquema: esquemaSemilla, Peticion: peticionFile, Base: base, HuellaOrigen: huella, SoloPruebas: true, Estado: "preparado", Criterio: CriterioEnvios}
	for _, r := range registros {
		semilla.Registros = append(semilla.Registros, Registro{Clave: r.Clave, Titulo: r.Titulo})
	}
	e := &Expediente{Version: 1, Nombre: nombre, Momento: momento.Add(time.Second).Format(time.RFC3339), Obligado: obligado, Subcapitulo: sub, Operacion: operacion, Ejercicio: ejercicio, Esquema: esquema, Peticion: peticionFile, Base: base, Motivo: nota, HuellaOrigen: huella, Estado: "preparado", Criterio: CriterioEnvios, Registros: registros}
	if err := recuperarLote(root, momento, semilla, e, semillaXML, peticion); err != nil {
		return nil, nil, err
	}
	existentes, err := Expedientes(root)
	if err != nil {
		return nil, nil, err
	}
	for _, anterior := range existentes {
		if anterior.Ejercicio != ejercicio || anterior.Subcapitulo != sub || anterior.Obligado.NIF != obligado.NIF || anterior.Estado == "retirado" {
			continue
		}
		if anterior.Nombre == semilla.Nombre && anterior.SoloPruebas {
			if !mismaPreparacion(anterior, semilla, semillaXML) {
				return nil, nil, fmt.Errorf("ya existe %s con otra revisión", anterior.Carpeta())
			}
			momento, err = time.Parse(time.RFC3339, anterior.Momento)
			if err != nil {
				return nil, nil, err
			}
		}
		if anterior.SoloPruebas {
			continue
		}
		if anterior.Nombre == nombre {
			if !mismaPreparacion(anterior, e, peticion) {
				return nil, nil, fmt.Errorf("ya existe %s con otra selección o petición", anterior.Carpeta())
			}
			instante, err := time.Parse(time.RFC3339, anterior.Momento)
			if err != nil {
				return nil, nil, err
			}
			previa, err := LeerExpediente(root, CarpetaEnvios+"/"+instante.Add(-time.Second).Format(sello)+"-"+semilla.Nombre)
			return previa, anterior, err
		}
		for _, r := range registros {
			if !slices.ContainsFunc(anterior.Registros, func(a Registro) bool { return a.Clave == r.Clave }) {
				continue
			}
			if slices.Contains(anterior.Reintentables(), r.Clave) {
				continue
			}
			if actuacionResueltaPara(anterior, r.Clave, base) {
				continue
			}
			resuelta, err := actuacionAcreditadaPorConsulta(root, anterior, r.Clave, base)
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %w", r.Clave, err)
			}
			if resuelta {
				continue
			}
			return nil, nil, fmt.Errorf("ya existe una actuación para %s en %s; resuelve o retira ese expediente primero", r.Clave, anterior.Carpeta())
		}
	}
	semilla.Momento, e.Momento = momento.Format(time.RFC3339), momento.Add(time.Second).Format(time.RFC3339)
	semilla.carpeta = CarpetaEnvios + "/" + momento.Format(sello) + "-" + semilla.Nombre
	e.carpeta = CarpetaEnvios + "/" + momento.Add(time.Second).Format(sello) + "-" + nombre
	semilla, err = conservarLote(root, semilla, semillaXML)
	if err != nil {
		return nil, nil, err
	}
	e, err = conservarLote(root, e, peticion)
	return semilla, e, err
}

func mismaPreparacion(a, b *Expediente, peticion []byte) bool {
	return a.PeticionSHA256 == archivos.DigestBytes(peticion) && a.Base == b.Base && a.Motivo == b.Motivo && a.HuellaOrigen == b.HuellaOrigen && a.Operacion == b.Operacion && a.SoloPruebas == b.SoloPruebas && a.Esquema == b.Esquema
}

func conservarLote(root string, e *Expediente, peticion []byte) (*Expediente, error) {
	folder := filepath.Join(root, e.carpeta)
	if actual, err := LeerExpediente(root, e.carpeta); err == nil {
		if !mismaPreparacion(actual, e, peticion) {
			return nil, fmt.Errorf("ya existe %s con otra petición", e.carpeta)
		}
		return actual, nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(folder, peticionFile))
	if err == nil {
		if archivos.DigestBytes(data) != archivos.DigestBytes(peticion) {
			return nil, fmt.Errorf("ya existe %s con otra petición", e.carpeta)
		}
		e.PeticionSHA256 = archivos.DigestBytes(peticion)
		err = archivos.CrearJSON(filepath.Join(folder, expedienteFile), e)
	} else if errors.Is(err, os.ErrNotExist) {
		err = crear(root, e, peticion)
	}
	return e, err
}

func recuperarLote(root string, momento time.Time, semilla, e *Expediente, semillaXML, peticion []byte) error {
	entries, err := os.ReadDir(filepath.Join(root, CarpetaEnvios))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, paso := range []struct {
		e   *Expediente
		xml []byte
	}{{semilla, semillaXML}, {e, peticion}} {
		for _, entry := range entries {
			if !entry.IsDir() || !strings.HasSuffix(entry.Name(), "-"+paso.e.Nombre) {
				continue
			}
			carpeta := CarpetaEnvios + "/" + entry.Name()
			if _, err := os.Stat(filepath.Join(root, carpeta, expedienteFile)); err == nil {
				continue
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
			instante, err := time.ParseInLocation(sello, strings.TrimSuffix(entry.Name(), "-"+paso.e.Nombre), momento.Location())
			if err != nil {
				return err
			}
			copia := *paso.e
			copia.Momento, copia.carpeta = instante.Format(time.RFC3339), carpeta
			if !copia.SoloPruebas {
				previa, err := LeerExpediente(root, CarpetaEnvios+"/"+instante.Add(-time.Second).Format(sello)+"-"+semilla.Nombre)
				if err != nil || !mismaPreparacion(previa, semilla, semillaXML) {
					return fmt.Errorf("el lote parcial %s no tiene semilla coincidente", carpeta)
				}
			}
			if _, err := conservarLote(root, &copia, paso.xml); err != nil {
				return err
			}
		}
	}
	return nil
}

func peticionesLote21(root string, o lroe.Obligado, ejercicio, tipo string, seleccion []SeleccionLote) ([]byte, []byte, []Registro, string, error) {
	r, err := RevisarAjustes(root, ejercicio)
	if err != nil {
		return nil, nil, nil, "", err
	}
	folder := filepath.Join(root, r.Consulta)
	pages, err := paginasEn(folder, ejercicio, lroe.Gastos.Codigo)
	if err != nil {
		return nil, nil, nil, "", err
	}
	for _, page := range pages {
		var c struct {
			Cabecera struct {
				Modelo, Subcapitulo, Operacion, Ejercicio string
				Obligado                                  struct{ NIF string } `xml:"ObligadoTributario"`
			}
		}
		if err := xml.Unmarshal(page, &c); err != nil {
			return nil, nil, nil, "", err
		}
		if c.Cabecera.Modelo != "140" || c.Cabecera.Subcapitulo != "2.1" || c.Cabecera.Operacion != "C00" || c.Cabecera.Ejercicio != ejercicio || c.Cabecera.Obligado.NIF != o.NIF {
			return nil, nil, nil, "", fmt.Errorf("consulta del lote no corresponde al obligado y ejercicio")
		}
	}
	gastos, err := gastosEn(folder, ejercicio)
	if err != nil {
		return nil, nil, nil, "", err
	}
	var elegidos []lroe.GastoRecibido
	var ajustes []lroe.AjusteGasto
	var registros []Registro
	for _, s := range seleccion {
		idx := slices.IndexFunc(r.Facturas, func(f FacturaAjustable) bool { return f.Clave == s.Clave })
		if idx < 0 {
			return nil, nil, nil, "", fmt.Errorf("%s no está en el libro", s.Clave)
		}
		f := r.Facturas[idx]
		if f.Huella != s.Huella {
			return nil, nil, nil, "", ErrOrigenDesfasado
		}
		if !lroe.Reescribible(f.EstadoLROE) {
			return nil, nil, nil, "", fmt.Errorf("%s no está vigente", s.Clave)
		}
		var encontrado *lroe.GastoRecibido
		for i := range gastos {
			if gastos[i].Clave == s.Clave {
				if encontrado != nil {
					return nil, nil, nil, "", fmt.Errorf("factura duplicada en la consulta")
				}
				encontrado = &gastos[i]
			}
		}
		if encontrado == nil {
			return nil, nil, nil, "", fmt.Errorf("factura ausente de consulta")
		}
		elegidos = append(elegidos, *encontrado)
		registro := Registro{Clave: s.Clave, Titulo: encontrado.Titulo()}
		if tipo == "ajustes_2_1" {
			if f.Estado != Pendiente || f.Ajuste == nil {
				return nil, nil, nil, "", fmt.Errorf("%s no tiene ajuste pendiente válido", s.Clave)
			}
			for _, aviso := range f.Avisos {
				if strings.Contains(aviso, "3.1") {
					return nil, nil, nil, "", fmt.Errorf("%s: %s", s.Clave, aviso)
				}
			}
			ajustes = append(ajustes, *f.Ajuste)
			registro.Cambios = f.Cambios
		}
		registros = append(registros, registro)
	}
	semilla, _, err := lroe.EscribirGastosConFactura(o, ejercicio, lroe.Alta, elegidos, nil)
	if err != nil {
		return nil, nil, nil, "", err
	}
	var peticion []byte
	if tipo == "anulacion_2_1" {
		peticion, err = lroe.AnularGastosConFactura(o, ejercicio, elegidos)
	} else {
		peticion, _, err = lroe.EscribirGastosConFactura(o, ejercicio, lroe.Modificacion, elegidos, ajustes)
	}
	return semilla, peticion, registros, r.Consulta, err
}

func peticionesLote22(root string, o lroe.Obligado, ejercicio, operacion string, seleccion []SeleccionLote) ([]byte, []byte, []Registro, string, error) {
	r, err := RevisarGastosSinFactura(root, ejercicio)
	if err != nil {
		return nil, nil, nil, "", err
	}
	if r.nif != o.NIF {
		return nil, nil, nil, "", fmt.Errorf("consulta del lote no corresponde al obligado")
	}
	pages, err := paginasEn(filepath.Join(root, r.Consulta), ejercicio, lroe.GastosSinFactura.Codigo)
	if err != nil {
		return nil, nil, nil, "", err
	}
	gastos, err := lroe.LeerGastosSinFacturaConsultados(pages...)
	if err != nil {
		return nil, nil, nil, "", err
	}
	var elegidos []lroe.GastoConsultadoSinFactura
	var registros []Registro
	importes := map[string]string{}
	for _, s := range seleccion {
		i := slices.IndexFunc(gastos, func(g lroe.GastoConsultadoSinFactura) bool { return g.Clave == s.Clave })
		if i < 0 {
			return nil, nil, nil, "", fmt.Errorf("%s no está en el libro", s.Clave)
		}
		g := gastos[i]
		if g.Huella != s.Huella {
			return nil, nil, nil, "", ErrOrigenDesfasado
		}
		if !lroe.Reescribible(g.Estado) {
			return nil, nil, nil, "", fmt.Errorf("%s no está vigente", s.Clave)
		}
		elegidos = append(elegidos, g)
		registro := Registro{Clave: s.Clave, Titulo: g.Gasto.FechaOperacion + " · " + g.Gasto.Concepto}
		if operacion == lroe.Modificacion {
			if s.Importe == "" {
				return nil, nil, nil, "", fmt.Errorf("falta el nuevo importe de %s", s.Clave)
			}
			importes[s.Clave] = s.Importe
			registro.Cambios = []lroe.Cambio{{Campo: "ImporteGastoIRPF", Antes: g.Gasto.Importe, Despues: s.Importe}}
		}
		registros = append(registros, registro)
	}
	semilla, err := lroe.EscribirGastosSinFacturaConsultados(o, ejercicio, lroe.Alta, elegidos, nil)
	if err != nil {
		return nil, nil, nil, "", err
	}
	peticion, err := lroe.EscribirGastosSinFacturaConsultados(o, ejercicio, operacion, elegidos, importes)
	return semilla, peticion, registros, r.Consulta, err
}
