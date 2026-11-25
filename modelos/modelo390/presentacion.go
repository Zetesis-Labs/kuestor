package modelo390

import (
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/Zetesis-Labs/kuestor/modelos/internal/archivobila"
	"github.com/Zetesis-Labs/kuestor/modelos/internal/datosiva"
)

type Presentacion struct {
	Declaracion  Declaracion
	XML, Fichero []byte
}

// GenerarPresentacion serializa una declaración preparada sin sustituir sus casillas.
// Preparar calcula las casillas derivadas antes de llamar a esta función.
func GenerarPresentacion(d Declaracion, nombre, idioma string, contexto ContextoDocumento) (Presentacion, error) {
	if incidencias := Validar(d); len(incidencias) != 0 {
		return Presentacion{}, fmt.Errorf("declaración inválida: %v", incidencias)
	}
	if _, err := datosPagoRIM(d); err != nil {
		return Presentacion{}, err
	}
	fraccionamiento, err := datosFraccionamientoRIM(d)
	if err != nil {
		return Presentacion{}, err
	}
	original := copiarDeclaracion(d)
	d.Textos = maps.Clone(d.Textos)
	if len(fraccionamiento) != 0 {
		if d.Textos == nil {
			d.Textos = map[string]string{}
		}
		d.Textos["1"] = "X"
	}
	d.Manuales = nil
	d.Casillas = maps.Clone(d.Casillas)
	d.Porcentajes = maps.Clone(d.Porcentajes)
	for k, v := range d.Casillas {
		if v.Centimos == 0 {
			delete(d.Casillas, k)
		}
	}
	for k, v := range d.Porcentajes {
		if v == 0 {
			delete(d.Porcentajes, k)
		}
	}
	rim, err := GenerarRegistrosImpresion(d, DocumentoPDF{Tipo: DocumentoNetImpreso, Idioma: idioma, Contexto: contexto})
	if err != nil {
		return Presentacion{}, err
	}
	fecha, hora := contexto.FechaCreacionFichero, contexto.HoraCreacionFichero
	if fecha == "" && hora == "" {
		fecha, hora = contexto.FechaGeneracion, contexto.HoraGeneracion
	}
	f, err := time.Parse("02/01/2006", fecha)
	if err != nil {
		return Presentacion{}, err
	}
	h, err := time.Parse("15:04:05", hora)
	if err != nil {
		return Presentacion{}, err
	}
	datos := datosiva.Datos{Detalle: fraccionamiento, IBAN: cuentaPago(d), Modelo: "390", Ejercicio: d.Ejercicio, Periodo: d.Periodo, NIF: d.Declarante.NIF, Nombre: d.Declarante.Nombre, TipoActividad: d.Actividad.Tipo, Epigrafe: d.Actividad.Epigrafe, DescripcionActividad: d.Actividad.Descripcion, CodigoPostal: d.Declarante.CodigoPostal, Telefono: d.Declarante.Telefono, Correo: d.Declarante.Correo, Importes: map[string]int64{}, Porcentajes: map[string]int64{}, Marcas: map[string]bool{}, Textos: d.Textos}
	for k, v := range d.Casillas {
		if v.Presente {
			datos.Importes[k] = int64(v.Centimos)
		}
	}
	for k, v := range d.Porcentajes {
		datos.Porcentajes[k] = int64(v)
	}
	for k, v := range d.PorcentajesCalculados {
		if v != 0 {
			datos.Porcentajes[k] = int64(v)
		} else {
			delete(datos.Porcentajes, k)
		}
	}
	delete(datos.Porcentajes, "195")
	if d.PorcentajeProrrataImpresion != 0 {
		datos.Porcentajes["195"] = int64(d.PorcentajeProrrataImpresion) * 1000
	}
	for k, v := range d.Marcas {
		datos.Marcas[k] = v
	}
	if d.SinActividad {
		datos.Marcas["111"] = true
	}
	if d.Complementaria {
		datos.Marcas["2"] = true
	}
	datos.Detalle = detallePresentacion(d)
	maps.Copy(datos.Detalle, fraccionamiento)
	xml, err := datosiva.GenerarXML(datos, datosiva.Contexto{Idioma: idioma, Fecha: contexto.FechaGeneracion, Hora: contexto.HoraGeneracion, FechaXML: f.Format("20060102"), HoraXML: h.Format("150405"), Sello: contexto.SelloElectronico}, rim)
	if err != nil {
		return Presentacion{}, err
	}
	fecha, hora = contexto.FechaCreacionZIP, contexto.HoraCreacionZIP
	if fecha != "" || hora != "" {
		f, err = time.Parse("02/01/2006", fecha)
		if err != nil {
			return Presentacion{}, err
		}
		h, err = time.Parse("15:04:05", hora)
		if err != nil {
			return Presentacion{}, err
		}
	}
	fichero, err := archivobila.Comprimir(xml, nombre, f.Format("20060102"), h.Format("150405"))
	if err != nil {
		return Presentacion{}, err
	}
	return Presentacion{Declaracion: original, XML: xml, Fichero: fichero}, nil
}

type PresentacionColectiva struct {
	Declaraciones []Declaracion
	XML, Fichero  []byte
}

// GenerarPresentacionColectiva genera un solo fichero para varios declarantes.
func GenerarPresentacionColectiva(declaraciones []Declaracion, nombre, idioma string, contextos []ContextoDocumento) (PresentacionColectiva, error) {
	if len(declaraciones) < 2 || len(declaraciones) != len(contextos) {
		return PresentacionColectiva{}, fmt.Errorf("declaraciones o contextos colectivos incompletos")
	}
	documentos := make([][]byte, len(declaraciones))
	identidades := map[string]bool{}
	for i, d := range declaraciones {
		if d.Ejercicio != declaraciones[0].Ejercicio || d.Periodo != declaraciones[0].Periodo {
			return PresentacionColectiva{}, fmt.Errorf("ejercicio o período distintos en el lote")
		}
		if identidades[d.Declarante.NIF] {
			return PresentacionColectiva{}, fmt.Errorf("110.GRV: declarante repetido en el lote")
		}
		identidades[d.Declarante.NIF] = true
		r, err := GenerarPresentacion(d, nombre, idioma, contextos[i])
		if err != nil {
			return PresentacionColectiva{}, err
		}
		documentos[i] = r.XML
	}
	xml, err := datosiva.AgruparXML(documentos)
	if err != nil {
		return PresentacionColectiva{}, err
	}
	c := contextos[0]
	fecha, hora := c.FechaCreacionZIP, c.HoraCreacionZIP
	if fecha == "" && hora == "" {
		fecha, hora = c.FechaCreacionFichero, c.HoraCreacionFichero
	}
	if fecha == "" && hora == "" {
		fecha, hora = c.FechaGeneracion, c.HoraGeneracion
	}
	f, err := time.Parse("02/01/2006", fecha)
	if err != nil {
		return PresentacionColectiva{}, err
	}
	h, err := time.Parse("15:04:05", hora)
	if err != nil {
		return PresentacionColectiva{}, err
	}
	fichero, err := archivobila.Comprimir(xml, nombre, f.Format("20060102"), h.Format("150405"))
	if err != nil {
		return PresentacionColectiva{}, err
	}
	copias := make([]Declaracion, len(declaraciones))
	for i, d := range declaraciones {
		copias[i] = copiarDeclaracion(d)
	}
	return PresentacionColectiva{Declaraciones: copias, XML: xml, Fichero: fichero}, nil
}

func copiarDeclaracion(d Declaracion) Declaracion {
	d.Casillas = maps.Clone(d.Casillas)
	d.Porcentajes = maps.Clone(d.Porcentajes)
	d.Marcas = maps.Clone(d.Marcas)
	d.Textos = maps.Clone(d.Textos)
	d.Manuales = maps.Clone(d.Manuales)
	d.Antecedentes = slices.Clone(d.Antecedentes)
	d.PorcentajesCalculados = maps.Clone(d.PorcentajesCalculados)
	d.Prorratas = slices.Clone(d.Prorratas)
	d.Facturas.Emitidas = slices.Clone(d.Facturas.Emitidas)
	d.Facturas.Recibidas = slices.Clone(d.Facturas.Recibidas)
	return d
}
