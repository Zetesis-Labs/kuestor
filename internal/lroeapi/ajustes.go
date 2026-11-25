package lroeapi

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// Estados de una factura del 2.1 frente a su ajuste: sin ajuste, pendiente mientras el LROE no lo recoge, aplicado
// cuando ya lo recoge, que no vale si no se podría enviar y sin factura si la factura ya no está entre las anotadas.
const (
	SinAjuste  = "sin_ajuste"
	Pendiente  = "pendiente"
	Aplicado   = "aplicado"
	NoVale     = "no_vale"
	SinFactura = "sin_factura"
)

// FacturaAjustable es una factura recibida del 2.1 tal como está anotada en la última consulta, con el ajuste que
// decidió el titular, lo que ese ajuste cambiaría y los avisos de lo que quedaría anotado.
type FacturaAjustable struct {
	Clave      string              `json:"clave"`
	Huella     string              `json:"huella,omitempty"`
	EstadoLROE string              `json:"estado_lroe,omitempty"`
	Factura    lroe.Factura        `json:"factura"`
	Lineas     []map[string]string `json:"lineas"`
	Ajuste     *lroe.AjusteGasto   `json:"ajuste"`
	Estado     string              `json:"estado"`
	Cambios    []lroe.Cambio       `json:"cambios"`
	Motivo     string              `json:"motivo,opcional"`
	Avisos     []string            `json:"avisos"`
}

// RevisionAjustes son las facturas del 2.1 de un ejercicio para decidir sus ajustes, con la consulta de la que salen,
// el fichero donde se guardan, los campos de línea que se pueden ajustar o completar y los valores admitidos de los
// que tienen lista.
type RevisionAjustes struct {
	Ejercicio    string                       `json:"ejercicio"`
	Consulta     string                       `json:"consulta"`
	Fichero      string                       `json:"fichero"`
	Facturas     []FacturaAjustable           `json:"facturas"`
	Ajustables   []string                     `json:"ajustables"`
	Completables []string                     `json:"completables"`
	Opciones     map[string]map[string]string `json:"opciones"`
}

var anyo = regexp.MustCompile(`^\d{4}$`)

func ficheroAjustes(ejercicio string) string { return "asistencia/lroe-gastos-" + ejercicio + ".json" }

func leerAjustes(root, ejercicio string) (Ajustes, error) {
	ajustes := Ajustes{Ejercicio: ejercicio}
	err := archivos.ReadJSON(filepath.Join(root, filepath.FromSlash(ficheroAjustes(ejercicio))), &ajustes)
	if errors.Is(err, os.ErrNotExist) {
		return ajustes, nil
	}
	if err == nil && ajustes.Ejercicio != ejercicio {
		err = fmt.Errorf("%s es del ejercicio %s", ficheroAjustes(ejercicio), ajustes.Ejercicio)
	}
	return ajustes, err
}

// anotadas son las facturas Correcto o aceptadas con errores del 2.1 del ejercicio en la última consulta y las referencias de los bienes
// dados de alta y en vigor («Correcto») en el 3.1 de cualquier ejercicio de esa consulta.
func anotadas(root, ejercicio string) (string, []lroe.GastoRecibido, map[string]bool, error) {
	if !anyo.MatchString(ejercicio) {
		return "", nil, nil, fmt.Errorf("ejercicio %q: cuatro cifras", ejercicio)
	}
	folder, ok := latest(root)
	if !ok {
		return "", nil, nil, fmt.Errorf("no hay ninguna consulta del LROE guardada: sincroniza antes")
	}
	gastos, err := gastosEn(folder, ejercicio)
	if err != nil {
		return "", nil, nil, err
	}
	gastos = slices.DeleteFunc(gastos, func(g lroe.GastoRecibido) bool { return !lroe.Reescribible(g.Estado) })
	bienes, err := bienesDeAlta(folder)
	if err != nil {
		return "", nil, nil, err
	}
	return archivos.Relative(root, folder), gastos, bienes, nil
}

// bienesDeAlta son las referencias de los bienes en vigor en el 3.1 de cualquier ejercicio de una consulta.
func bienesDeAlta(folder string) (map[string]bool, error) {
	bienes := map[string]bool{}
	files, _ := filepath.Glob(filepath.Join(folder, "140-*-"+lroe.BienesAlta.Codigo+"-p*.xml"))
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		anotados, err := lroe.LeerBienesAnotados(data)
		if err != nil {
			return nil, err
		}
		for _, b := range anotados {
			if b.Estado == "Correcto" {
				bienes[strings.TrimPrefix(b.Clave, lroe.BienesAlta.Codigo+"|")] = true
			}
		}
	}
	return bienes, nil
}

func revisar(g lroe.GastoRecibido, ajuste *lroe.AjusteGasto, bienes map[string]bool) FacturaAjustable {
	f := FacturaAjustable{Clave: g.Clave, Huella: lroe.HuellaGastoRecibido(g), EstadoLROE: g.Estado, Factura: g.Factura(), Lineas: g.Detalles(), Ajuste: ajuste, Estado: SinAjuste,
		Cambios: []lroe.Cambio{}, Avisos: []string{}}
	quedan := g.Detalles()
	if ajuste != nil {
		cambios, err := g.Cambios(*ajuste)
		switch {
		case err != nil:
			f.Estado, f.Motivo = NoVale, err.Error()
		case len(cambios) == 0:
			f.Estado = Aplicado
		default:
			f.Estado, f.Cambios = Pendiente, cambios
			for _, l := range ajuste.Lineas {
				for campo, valor := range l.Campos {
					quedan[l.Linea-1][campo] = valor
				}
			}
		}
	}
	for i, linea := range quedan {
		if linea["Concepto"] == "" && linea["BienAfectoIRPFYOIVA"] != "R" && linea["BienAfectoIRPFYOIVA"] != "I" {
			f.Avisos = append(f.Avisos, fmt.Sprintf("línea %d sin concepto del IRPF", i+1))
		}
		if ref := linea["ReferenciaBien"]; ref != "" && !bienes[ref] {
			f.Avisos = append(f.Avisos, fmt.Sprintf("línea %d: el bien %s no está dado de alta en el 3.1", i+1, ref))
		}
		if aviso := lroe.AvisoBienDeInversion(linea["BienAfectoIRPFYOIVA"], linea["BaseImponible"]); aviso != "" {
			f.Avisos = append(f.Avisos, fmt.Sprintf("línea %d: %s", i+1, aviso))
		}
	}
	return f
}

// RevisarAjustes pone cada factura del 2.1 del ejercicio, según la última consulta, junto a su ajuste: si está
// pendiente, aplicado o no vale. Los ajustes de facturas que ya no están anotadas se enseñan aparte, sin factura.
func RevisarAjustes(root, ejercicio string) (RevisionAjustes, error) {
	consulta, gastos, bienes, err := anotadas(root, ejercicio)
	if err != nil {
		return RevisionAjustes{}, err
	}
	ajustes, err := leerAjustes(root, ejercicio)
	if err != nil {
		return RevisionAjustes{}, err
	}
	porClave := map[string]*lroe.AjusteGasto{}
	for i := range ajustes.Ajustes {
		porClave[ajustes.Ajustes[i].Clave] = &ajustes.Ajustes[i]
	}
	r := RevisionAjustes{Ejercicio: ejercicio, Consulta: consulta, Fichero: ficheroAjustes(ejercicio), Facturas: []FacturaAjustable{},
		Ajustables: lroe.CamposAjustables, Completables: lroe.CamposCompletables, Opciones: map[string]map[string]string{}}
	vistas := map[string]bool{}
	for _, g := range gastos {
		vistas[g.Clave] = true
		r.Facturas = append(r.Facturas, revisar(g, porClave[g.Clave], bienes))
	}
	slices.SortStableFunc(r.Facturas, func(a, b FacturaAjustable) int {
		return strings.Compare(a.Factura.Recepcion+a.Clave, b.Factura.Recepcion+b.Clave)
	})
	for i, a := range ajustes.Ajustes {
		if !vistas[a.Clave] {
			r.Facturas = append(r.Facturas, FacturaAjustable{Clave: a.Clave, Ajuste: &ajustes.Ajustes[i], Estado: SinFactura, Cambios: []lroe.Cambio{},
				Motivo: "no está entre las facturas en vigor del 2.1 de " + filepath.Base(consulta), Avisos: []string{}})
		}
	}
	for _, campo := range []string{"Concepto", "BienAfectoIRPFYOIVA", "OperacionEnRecargoDeEquivalenciaORegimenSimplificado"} {
		r.Opciones[campo] = lroe.Opciones(campo)
	}
	return r, nil
}

// GuardarAjuste guarda en asistencia/ lo que el titular decide de una factura del 2.1: lo que pide para cada línea
// junto con el ajuste que ya tenía (lroe.Decidir). Sin líneas ni fechas quita el ajuste; si lo pedido no cambia nada de lo
// anotado, la factura también se queda sin ajuste. Un ajuste que no se podría enviar no se guarda. De una factura que
// ya no está anotada solo se puede quitar.
func GuardarAjuste(root, ejercicio, clave string, lineas []lroe.AjusteLinea, nota string, fechas ...lroe.AjusteFechas) (FacturaAjustable, error) {
	return GuardarAjusteConImportes(root, ejercicio, clave, lineas, nota, lroe.AjusteImportes{}, fechas...)
}

// GuardarAjusteConImportes guarda también la corrección explícita de base, tipo, cuota soportada y total.
func GuardarAjusteConImportes(root, ejercicio, clave string, lineas []lroe.AjusteLinea, nota string, importes lroe.AjusteImportes, fechas ...lroe.AjusteFechas) (FacturaAjustable, error) {
	consulta, gastos, bienes, err := anotadas(root, ejercicio)
	if err != nil {
		return FacturaAjustable{}, err
	}
	ajustes, err := leerAjustes(root, ejercicio)
	if err != nil {
		return FacturaAjustable{}, err
	}
	i := slices.IndexFunc(ajustes.Ajustes, func(a lroe.AjusteGasto) bool { return a.Clave == clave })
	var previo lroe.AjusteGasto
	if i >= 0 {
		previo = ajustes.Ajustes[i]
	}
	j := slices.IndexFunc(gastos, func(g lroe.GastoRecibido) bool { return g.Clave == clave })
	var nuevo lroe.AjusteGasto
	pedido := len(lineas) > 0 || len(fechas) > 0 || importes.Correccion != nil || importes.ImporteTotal != nil
	switch {
	case j < 0 && pedido:
		return FacturaAjustable{}, fmt.Errorf("%s no está entre las facturas en vigor del 2.1 de %s: su ajuste solo se puede quitar", clave, filepath.Base(consulta))
	case j >= 0 && pedido:
		if nuevo, err = gastos[j].DecidirConImportes(previo, lineas, nota, importes, fechas...); err != nil {
			return FacturaAjustable{}, err
		}
	}
	vacio := len(nuevo.Lineas) == 0 && !nuevo.InvertirSigno && nuevo.ImporteTotal == "" && nuevo.FechaRecepcion == "" && nuevo.FechaOperacion == nil
	switch {
	case vacio && i >= 0:
		ajustes.Ajustes = slices.Delete(ajustes.Ajustes, i, i+1)
	case !vacio && i >= 0:
		ajustes.Ajustes[i] = nuevo
	case !vacio:
		ajustes.Ajustes = append(ajustes.Ajustes, nuevo)
	}
	if ajustes.Criterio == "" {
		ajustes.Criterio = "Ajustes del titular al 2.1 del " + ejercicio + " decididos en el panel: de cada factura, los campos que cambian " +
			"respecto de lo anotado en el LROE."
	}
	if ajustes.Ajustes == nil {
		ajustes.Ajustes = []lroe.AjusteGasto{}
	}
	if err := archivos.WriteJSON(filepath.Join(root, filepath.FromSlash(ficheroAjustes(ejercicio))), ajustes, 0o644); err != nil {
		return FacturaAjustable{}, err
	}
	if j < 0 {
		return FacturaAjustable{Clave: clave, Estado: SinFactura, Cambios: []lroe.Cambio{}, Avisos: []string{}}, nil
	}
	if vacio {
		return revisar(gastos[j], nil, bienes), nil
	}
	return revisar(gastos[j], &nuevo, bienes), nil
}

// PrepararAjustes forma con los ajustes pendientes del 2.1 de un ejercicio la semilla para el entorno de pruebas y
// la modificación, como «kuestor lroe gastos». No prepara nada si algún ajuste no vale o si alguno referencia un bien
// que no está dado de alta en el 3.1, que tiene que ir antes.
func PrepararAjustes(root string, momento time.Time, nombre string, obligado lroe.Obligado, ejercicio string) (*Expediente, *Expediente, error) {
	r, err := RevisarAjustes(root, ejercicio)
	if err != nil {
		return nil, nil, err
	}
	ajustes, err := leerAjustes(root, ejercicio)
	if err != nil {
		return nil, nil, err
	}
	pendientes := Ajustes{Ejercicio: ejercicio, Criterio: ajustes.Criterio}
	var problemas []string
	for _, f := range r.Facturas {
		switch f.Estado {
		case NoVale:
			problemas = append(problemas, f.Factura.Emisor+" · "+f.Factura.Numero+": "+f.Motivo)
		case Pendiente:
			for _, aviso := range f.Avisos {
				if strings.Contains(aviso, "3.1") {
					problemas = append(problemas, f.Factura.Emisor+" · "+f.Factura.Numero+": "+aviso)
				}
			}
			pendientes.Ajustes = append(pendientes.Ajustes, *f.Ajuste)
		}
	}
	if len(problemas) > 0 {
		return nil, nil, fmt.Errorf("no se prepara nada:\n%s", strings.Join(problemas, "\n"))
	}
	if len(pendientes.Ajustes) == 0 {
		return nil, nil, fmt.Errorf("no hay ajustes pendientes del 2.1 del %s: el LROE ya recoge todos", ejercicio)
	}
	semilla, err := PrepararGastos(root, momento, nombre+"-semilla", obligado, pendientes, lroe.Alta)
	if err != nil {
		return nil, nil, err
	}
	modificacion, err := PrepararGastos(root, momento.Add(time.Second), nombre, obligado, pendientes, lroe.Modificacion)
	if err != nil {
		return nil, nil, err
	}
	return semilla, modificacion, nil
}
