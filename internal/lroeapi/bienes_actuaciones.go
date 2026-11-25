package lroeapi

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/nucleo/lroe"
)

// ActuacionBien describe una decisión sobre una anotación del capítulo 3.
type ActuacionBien struct {
	Ejercicio   string            `json:"ejercicio"`
	Subcapitulo string            `json:"subcapitulo"`
	Operacion   string            `json:"operacion"`
	Clave       string            `json:"clave"`
	Huella      string            `json:"huella"`
	Nota        string            `json:"nota"`
	Campos      map[string]string `json:"campos"`
}

type FacturaBien struct {
	Clave     string `json:"clave"`
	Titulo    string `json:"titulo"`
	Ejercicio string `json:"ejercicio"`
}

type AnotacionBien struct {
	Subcapitulo string            `json:"subcapitulo"`
	Clave       string            `json:"clave"`
	Referencia  string            `json:"referencia"`
	Estado      string            `json:"estado"`
	Huella      string            `json:"huella"`
	Campos      map[string]string `json:"campos"`
	Facturas    []FacturaBien     `json:"facturas"`
}

type RevisionBienes struct {
	Ejercicio   string            `json:"ejercicio"`
	Consulta    string            `json:"consulta"`
	Anotaciones []AnotacionBien   `json:"anotaciones"`
	Referencias map[string]string `json:"-"`
}

var subcapitulosBienes = []lroe.Subcapitulo{lroe.BienesAlta, lroe.BienesMejora, lroe.BienesBaja, lroe.BienesRegularizacion}

func bienesConsultadosEn(folder, ejercicio string) ([]lroe.BienConsultado, error) {
	var todos []lroe.BienConsultado
	nif := ""
	for _, sub := range subcapitulosBienes {
		paginas, err := paginasEn(folder, ejercicio, sub.Codigo)
		if err != nil {
			return nil, fmt.Errorf("sincroniza el capítulo de bienes completo: %w", err)
		}
		for _, pagina := range paginas {
			var cab struct {
				Cabecera struct {
					Ejercicio string
					Obligado  struct{ NIF string } `xml:"ObligadoTributario"`
				}
			}
			if err := xml.Unmarshal(pagina, &cab); err != nil {
				return nil, err
			}
			if nif == "" {
				nif = cab.Cabecera.Obligado.NIF
			}
			if nif == "" || nif != cab.Cabecera.Obligado.NIF {
				return nil, fmt.Errorf("las consultas de bienes pertenecen a distintos obligados")
			}
			if cab.Cabecera.Ejercicio != ejercicio {
				return nil, fmt.Errorf("consulta de otro ejercicio")
			}
		}
		bienes, err := lroe.LeerBienesConsultados(sub, paginas...)
		if err != nil {
			return nil, err
		}
		for _, b := range bienes {
			if b.Ejercicio != ejercicio {
				return nil, fmt.Errorf("consulta de otro ejercicio")
			}
		}
		todos = append(todos, bienes...)
	}
	return todos, nil
}

// RevisarBienes muestra los campos acreditados por la última consulta, sin rellenar importes ausentes.
func RevisarBienes(root, ejercicio string) (RevisionBienes, error) {
	r := RevisionBienes{Ejercicio: ejercicio, Anotaciones: []AnotacionBien{}}
	if !anyo.MatchString(ejercicio) {
		return r, fmt.Errorf("el ejercicio son cuatro cifras")
	}
	folder, ok := latest(root)
	if !ok {
		return r, fmt.Errorf("sincroniza antes el LROE")
	}
	bienes, err := bienesConsultadosEn(folder, ejercicio)
	if err != nil {
		return r, err
	}
	r.Consulta = archivos.Relative(root, folder)
	dependencias := bienes
	r.Referencias = map[string]string{}
	for _, b := range dependencias {
		if b.Subcapitulo == "3.1" && b.Ejercicio == ejercicio && b.Estado == "Correcto" {
			r.Referencias[b.Referencia()] = b.Referencia() + " · alta " + b.Ejercicio
		}
	}

	for _, b := range bienes {
		facturas, err := facturasDeBien(folder, ejercicio, b.Referencia(), false)
		if err != nil {
			return r, err
		}
		if len(facturas) == 0 {
			facturas = []FacturaBien{}
		}
		r.Anotaciones = append(r.Anotaciones, AnotacionBien{Subcapitulo: b.Subcapitulo, Clave: b.Clave, Referencia: b.Referencia(), Estado: b.Estado, Huella: b.Huella, Campos: b.Campos(), Facturas: facturas})
	}
	return r, nil
}

// PrepararActuacionBien conserva una petición y las semillas ordenadas para su ensayo, sin enviar nada.
func PrepararActuacionBien(root string, momento time.Time, nombre string, obligado lroe.Obligado, p ActuacionBien) ([]*Expediente, *Expediente, error) {
	if !safeName.MatchString(nombre) || len(nombre) > 48 || !anyo.MatchString(p.Ejercicio) || strings.TrimSpace(p.Nota) == "" {
		return nil, nil, fmt.Errorf("indica nombre de hasta 48 caracteres, ejercicio y motivo documentado")
	}
	sub, err := subcapitulo(p.Subcapitulo)
	if err != nil {
		return nil, nil, err
	}
	esquema, err := lroe.EsquemaBienes(sub, p.Operacion)
	if err != nil {
		return nil, nil, err
	}
	folder, ok := latest(root)
	if !ok {
		return nil, nil, fmt.Errorf("sincroniza antes el LROE")
	}
	bienes, err := bienesConsultadosEn(folder, p.Ejercicio)
	if err != nil {
		return nil, nil, err
	}
	paginaBase, err := paginasEn(folder, p.Ejercicio, "3.1")
	if err != nil {
		return nil, nil, err
	}
	var cabBase struct {
		Cabecera struct {
			Obligado struct{ NIF string } `xml:"ObligadoTributario"`
		}
	}
	if err = xml.Unmarshal(paginaBase[0], &cabBase); err != nil {
		return nil, nil, err
	}
	if cabBase.Cabecera.Obligado.NIF != obligado.NIF {
		return nil, nil, fmt.Errorf("consulta de otro obligado")
	}
	for _, b := range bienes {
		if b.NIF != obligado.NIF {
			return nil, nil, fmt.Errorf("consulta de otro obligado")
		}
	}
	var origen *lroe.BienConsultado
	campos := maps.Clone(p.Campos)
	if p.Operacion != lroe.Alta {
		for _, b := range bienes {
			if b.Clave == p.Clave {
				copia := b
				origen = &copia
			}
		}
		if origen == nil || p.Huella == "" || origen.Huella != p.Huella {
			return nil, nil, ErrOrigenDesfasado
		}
		if !lroe.Reescribible(origen.Estado) {
			return nil, nil, fmt.Errorf("el bien no está vigente")
		}
		campos = origen.Campos()
		for k, v := range p.Campos {
			if v == "" {
				delete(campos, k)
			} else {
				campos[k] = v
			}
		}
	} else if p.Clave != "" || p.Huella != "" {
		return nil, nil, fmt.Errorf("un alta no lleva clave ni huella de otra anotación")
	}
	ref := campos["ReferenciaBien"]
	clave := sub.Codigo + "|" + ref
	if p.Operacion == lroe.Alta {
		for _, b := range bienes {
			if b.Clave == clave && b.Estado != "Anulado" {
				return nil, nil, fmt.Errorf("ya existe el bien %s; modifica la anotación vigente", clave)
			}
		}
	}
	dependencias := bienes
	padres, err := dependenciasBien(dependencias, p.Subcapitulo, p.Operacion, campos, p.Ejercicio)
	if err != nil {
		return nil, nil, err
	}
	if p.Operacion == lroe.Anulacion && (p.Subcapitulo == "3.1" || p.Subcapitulo == "3.2") {
		facturas, err := facturasDeBien(folder, p.Ejercicio, ref, true)
		if err != nil {
			return nil, nil, err
		}
		if len(facturas) > 0 {
			return nil, nil, fmt.Errorf("el bien tiene facturas vinculadas; resuelve esa relación antes de anularlo")
		}
	}

	var peticion []byte
	if origen == nil {
		peticion, err = lroe.EscribirAltaBienDesdeCampos(obligado, p.Ejercicio, sub, campos)
	} else {
		var cambios map[string]map[string]string
		if p.Operacion == lroe.Modificacion {
			cambios = map[string]map[string]string{origen.Clave: p.Campos}
		} else if len(p.Campos) > 0 {
			return nil, nil, fmt.Errorf("la anulación no admite cambios de campos")
		}
		peticion, err = lroe.EscribirBienesConsultados(obligado, p.Ejercicio, sub, p.Operacion, []lroe.BienConsultado{*origen}, cambios)
	}
	if err != nil {
		return nil, nil, err
	}
	if err = ValidarXSD(peticion, esquema); err != nil {
		return nil, nil, err
	}
	base := archivos.Relative(root, folder)
	decision, err := json.Marshal(p)
	if err != nil {
		return nil, nil, err
	}
	huella := archivos.DigestBytes(decision)
	nuevo := func(n string, s lroe.Subcapitulo, op, xsd string, solo bool, rs []Registro, instante time.Time) *Expediente {
		return &Expediente{Version: 1, Nombre: n, Momento: instante.Format(time.RFC3339), Obligado: obligado, Subcapitulo: s.Codigo, Operacion: op, Ejercicio: p.Ejercicio, Esquema: xsd, Peticion: peticionFile, Base: base, Motivo: strings.TrimSpace(p.Nota), HuellaOrigen: huella, SoloPruebas: solo, Estado: "preparado", Criterio: CriterioEnvios, Registros: rs, carpeta: CarpetaEnvios + "/" + instante.Format(sello) + "-" + n}
	}
	registros := []Registro{{Clave: clave, Titulo: ref}}
	e := nuevo(nombre, sub, p.Operacion, esquema, false, registros, momento.Add(5*time.Second))
	semillas := []*Expediente{}

	fuentes := slices.Clone(padres)
	if origen != nil {
		fuentes = append(fuentes, *origen)
	}
	type semillaPendiente struct {
		e   *Expediente
		xml []byte
	}
	pendientes := []semillaPendiente{}
	for i, fuente := range fuentes {
		subFuente, err := subcapitulo(fuente.Subcapitulo)
		if err != nil {
			return nil, nil, err
		}
		contenido, err := lroe.EscribirBienesConsultados(obligado, fuente.Ejercicio, subFuente, lroe.Alta, []lroe.BienConsultado{fuente}, nil)
		if err != nil {
			return nil, nil, err
		}
		xsd, err := lroe.EsquemaBienes(subFuente, lroe.Alta)
		if err != nil {
			return nil, nil, err
		}
		if err = ValidarXSD(contenido, xsd); err != nil {
			return nil, nil, err
		}
		sufijo := "-semilla"
		if len(fuentes) > 1 {
			sufijo = fmt.Sprintf("-semilla-%d", i+1)
		}
		semilla := nuevo(nombre+sufijo, subFuente, lroe.Alta, xsd, true, []Registro{{Clave: fuente.Clave, Titulo: fuente.Referencia()}}, momento.Add(time.Duration(i)*time.Second))
		semilla.Ejercicio = fuente.Ejercicio
		pendientes = append(pendientes, semillaPendiente{semilla, contenido})
	}

	semillasEsperadas := make([]*Expediente, len(pendientes))
	xmlSemillas := make([][]byte, len(pendientes))
	for i, p := range pendientes {
		semillasEsperadas[i] = p.e
		xmlSemillas[i] = p.xml
	}
	if err = recuperarPreparacionBien(root, e, peticion, semillasEsperadas, xmlSemillas); err != nil {
		return nil, nil, err
	}
	anteriores, err := Expedientes(root)
	if err != nil {
		return nil, nil, err
	}
	for _, a := range anteriores {
		if a.Nombre == nombre && a.Ejercicio == p.Ejercicio && a.Subcapitulo == sub.Codigo && a.Obligado.NIF == obligado.NIF {
			if !mismaPreparacion(a, e, peticion) {
				return nil, nil, fmt.Errorf("ya existe %s con otra decisión", a.Carpeta())
			}
			if a.Estado == "retirado" {
				return nil, nil, fmt.Errorf("ya existe %s retirado: usa otro nombre", a.Carpeta())
			}
			e = a
		}
	}
	if err = ComprobarActuacionesPrevias(root, e); err != nil {
		return nil, nil, err
	}
	if err = comprobarActuacionesRelacionadasBien(root, e, peticion); err != nil {
		return nil, nil, err
	}
	for _, pendiente := range pendientes {
		semilla, err := conservarLote(root, pendiente.e, pendiente.xml)
		if err != nil {
			return nil, nil, err
		}
		semillas = append(semillas, semilla)
	}

	e, err = conservarLote(root, e, peticion)
	return semillas, e, err
}

func comprobarVigentesBienes(root string, e *Expediente, consulta Envio) error {
	peticion, err := os.ReadFile(filepath.Join(root, e.Carpeta(), e.Peticion))
	if err != nil {
		return err
	}
	if archivos.DigestBytes(peticion) != e.PeticionSHA256 {
		return fmt.Errorf("la petición del bien cambió")
	}
	if err = comprobarActuacionesRelacionadasBien(root, e, peticion); err != nil {
		return err
	}
	pedidos, err := lroe.LeerPeticionesBienes(peticion)
	if err != nil {
		return err
	}
	if len(pedidos) != 1 {
		return fmt.Errorf("el expediente debe contener una actuación de bien")
	}
	pedido := pedidos[0]
	if pedido.NIF != e.Obligado.NIF || pedido.Ejercicio != e.Ejercicio || pedido.Subcapitulo != e.Subcapitulo || pedido.Operacion != e.Operacion {
		return fmt.Errorf("la petición no corresponde al expediente")
	}
	baseFolder := filepath.Join(root, e.Base)
	anteriores, err := bienesConsultadosEn(baseFolder, e.Ejercicio)
	if err != nil {
		return err
	}
	ejercicios := []string{e.Ejercicio}
	temporal, err := os.MkdirTemp("", "kuestor-preflight-bienes-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(temporal)
	for _, ejercicio := range ejercicios {
		subs := slices.Clone(subcapitulosBienes)
		if e.Operacion == lroe.Anulacion && (e.Subcapitulo == "3.1" || e.Subcapitulo == "3.2") {
			subs = append(subs, lroe.Gastos, lroe.GastosSinFactura)
		}
		for _, sub := range subs {
			paginas, err := consultar(consulta, e.Obligado, sub, ejercicio, time.Time{})
			if err != nil {
				return err
			}
			for i, p := range paginas {
				if err := comprobarCabeceraConsultaBien(p.data, e.Obligado.NIF, ejercicio); err != nil {
					return err
				}
				if err := os.WriteFile(filepath.Join(temporal, fmt.Sprintf("140-%s-%s-p%d.xml", ejercicio, sub.Codigo, i+1)), p.data, 0600); err != nil {
					return err
				}
			}
		}
	}
	actuales, err := bienesConsultadosEn(temporal, e.Ejercicio)
	if err != nil {
		return err
	}
	campos := pedido.Campos()
	i := slices.IndexFunc(actuales, func(b lroe.BienConsultado) bool { return b.Clave == pedido.Clave })
	if e.Operacion == lroe.Alta {
		if i >= 0 && actuales[i].Estado != "Anulado" {
			return fmt.Errorf("el bien ya está anotado; revisa el libro")
		}
	} else {
		j := slices.IndexFunc(anteriores, func(b lroe.BienConsultado) bool { return b.Clave == pedido.Clave })
		if i < 0 || j < 0 || actuales[i].Huella != anteriores[j].Huella {
			return fmt.Errorf("los bienes cambiaron en el LROE: prepara otra revisión")
		}
		if e.Operacion == lroe.Anulacion {
			campos = actuales[i].Campos()
		}
	}
	dependencias := actuales
	if _, err = dependenciasBien(dependencias, e.Subcapitulo, e.Operacion, campos, e.Ejercicio); err != nil {
		return err
	}
	if e.Operacion == lroe.Anulacion && (e.Subcapitulo == "3.1" || e.Subcapitulo == "3.2") {
		facturas, err := facturasDeBien(temporal, e.Ejercicio, pedido.Referencia(), true)
		if err != nil {
			return err
		}
		if len(facturas) > 0 {
			return fmt.Errorf("el bien tiene gastos vinculados; resuelve la relación antes de anular")
		}
	}
	return nil
}

func comprobarCabeceraConsultaBien(data []byte, nif, ejercicio string) error {
	var c struct {
		Cabecera struct {
			Ejercicio string
			Operacion string
			Obligado  struct{ NIF string } `xml:"ObligadoTributario"`
		}
	}
	if err := xml.Unmarshal(data, &c); err != nil {
		return err
	}
	if c.Cabecera.Ejercicio != ejercicio || c.Cabecera.Operacion != "C00" || c.Cabecera.Obligado.NIF != nif {
		return fmt.Errorf("la consulta no corresponde al obligado y ejercicio esperados")
	}
	return nil
}

func dependenciasBien(bienes []lroe.BienConsultado, sub, operacion string, campos map[string]string, ejercicio string) ([]lroe.BienConsultado, error) {
	ref := campos["ReferenciaBien"]
	var padre *lroe.BienConsultado
	original := ref
	if sub == "3.2" {
		original = campos["ReferenciaBienOriginal"]
	}
	for _, b := range bienes {
		if b.Subcapitulo == "3.1" && b.Ejercicio == ejercicio && b.Referencia() == original && b.Estado == "Correcto" {
			copia := b
			padre = &copia
		}
		if b.Estado == "Anulado" {
			continue
		}
		if b.Ejercicio == ejercicio && operacion == lroe.Alta && (sub == "3.1" || sub == "3.2") && (b.Subcapitulo == "3.1" || b.Subcapitulo == "3.2") && b.Referencia() == ref {
			return nil, fmt.Errorf("la referencia %s ya existe como alta o mejora", ref)
		}
		if operacion == lroe.Anulacion && (sub == "3.1" || sub == "3.2") && b.Clave != sub+"|"+ref {
			if b.Campos()["ReferenciaBienOriginal"] == ref || (b.Referencia() == ref && (b.Subcapitulo == "3.3" || b.Subcapitulo == "3.4")) {
				return nil, fmt.Errorf("el bien tiene una mejora, baja o regularización vigente; resuelve sus dependencias antes de anular")
			}
		}
		if sub == "3.3" && operacion != lroe.Anulacion && b.Subcapitulo == "3.2" && b.Campos()["ReferenciaBienOriginal"] == ref {
			return nil, fmt.Errorf("B4_2000334: no se admite la baja de un bien con mejoras asociadas")
		}
		if sub == "3.1" && operacion == lroe.Modificacion && b.Subcapitulo == "3.4" && b.Referencia() == ref {
			for _, alta := range bienes {
				if alta.Subcapitulo == "3.1" && alta.Referencia() == ref && alta.Campos()["MarcaBienInversionEfectosIVA"] != campos["MarcaBienInversionEfectosIVA"] {
					return nil, fmt.Errorf("B4_2000095: no se cambia la marca IVA con regularizaciones vigentes")
				}
			}
		}
	}
	if sub == "3.1" {
		return nil, nil
	}
	if padre == nil {
		return nil, fmt.Errorf("el bien original %s necesita un alta correcta en el 3.1 del ejercicio %s; incorpora el bien al libro de ese ejercicio y revisa su amortización acumulada", original, ejercicio)
	}
	if operacion != lroe.Anulacion {
		if sub == "3.4" && padre.Campos()["MarcaBienInversionEfectosIVA"] != "S" {
			return nil, fmt.Errorf("la regularización requiere un bien marcado de inversión a efectos del IVA")
		}
		if sub == "3.3" && campos["FechaOperacion"] <= padre.Campos()["FechaOperacion"] {
			return nil, fmt.Errorf("la baja debe ser posterior a la operación de alta")
		}
	}
	return []lroe.BienConsultado{*padre}, nil
}

func facturasDeBien(folder, ejercicio, ref string, exigir bool) ([]FacturaBien, error) {
	files, err := filepath.Glob(filepath.Join(folder, "140-"+ejercicio+"-2.1-p*.xml"))
	if err != nil {
		return nil, err
	}
	if exigir && len(files) == 0 {
		return nil, fmt.Errorf("sincroniza las facturas antes de anular un bien")
	}
	resultado := []FacturaBien{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			return nil, err
		}
		gastos, err := lroe.LeerGastosRecibidos(data)
		if err != nil {
			return nil, err
		}
		for _, g := range gastos {
			if g.Estado == "Anulado" {
				continue
			}
			for _, d := range g.Detalles() {
				if d["ReferenciaBien"] == ref {
					resultado = append(resultado, FacturaBien{Clave: g.Clave, Titulo: g.Titulo(), Ejercicio: g.Ejercicio()})
					break
				}
			}
		}
	}

	if exigir {
		ejercicios := []string{ejercicio}
		for _, a := range ejercicios {
			paginas, err := paginasEn(folder, a, "2.1")
			if err != nil {
				return nil, err
			}
			if _, err = lroe.LeerGastosRecibidos(paginas...); err != nil {
				return nil, err
			}
			paginas, err = paginasEn(folder, a, "2.2")
			if err != nil {
				return nil, err
			}
			if _, err = lroe.LeerGastosSinFacturaConsultados(paginas...); err != nil {
				return nil, err
			}
			for _, pagina := range paginas {
				var doc struct {
					Gastos []struct {
						Datos struct {
							Renta struct {
								Referencia string `xml:"ReferenciaBien"`
							}
						} `xml:"DatosGasto"`
						Situacion struct {
							Estado string `xml:"EstadoRegistro"`
						} `xml:"SituacionRegistro"`
					} `xml:"Gastos>Gasto"`
				}
				if err := xml.Unmarshal(pagina, &doc); err != nil {
					return nil, err
				}
				for _, g := range doc.Gastos {
					if g.Datos.Renta.Referencia == ref && g.Situacion.Estado != "Anulado" {
						return nil, fmt.Errorf("el bien tiene gastos sin factura vinculados en %s", a)
					}
				}
			}
		}
	}
	return resultado, nil
}

func comprobarActuacionesRelacionadasBien(root string, e *Expediente, peticion []byte) error {
	refs, err := referenciasPeticionBien(root, e, peticion)
	if err != nil {
		return err
	}
	anteriores, err := Expedientes(root)
	if err != nil {
		return err
	}
	for _, a := range anteriores {
		if a.Carpeta() == e.Carpeta() || a.SoloPruebas || a.Estado == "retirado" || a.Obligado.NIF != e.Obligado.NIF || a.Ejercicio != e.Ejercicio || !esSubcapituloBienes(a.Subcapitulo) {
			continue
		}
		if a.Subcapitulo == e.Subcapitulo && a.Ejercicio == e.Ejercicio {
			continue
		}
		contenido, err := os.ReadFile(filepath.Join(root, a.Carpeta(), a.Peticion))
		if err != nil {
			return err
		}
		otras, err := referenciasPeticionBien(root, a, contenido)
		if err != nil {
			return err
		}
		relacion := false
		for ref := range refs {
			if otras[ref] {
				relacion = true
				break
			}
		}
		if !relacion {
			continue
		}
		for _, r := range a.Registros {
			if slices.Contains(a.Reintentables(), r.Clave) || actuacionResueltaPara(a, r.Clave, e.Base) {
				continue
			}
			resuelta, err := actuacionAcreditadaPorConsulta(root, a, r.Clave, e.Base)
			if err != nil {
				return err
			}
			if !resuelta {
				return fmt.Errorf("ya existe una actuación relacionada con el bien en %s; resuélvela o retírala antes", a.Carpeta())
			}
		}
	}
	return nil
}

func referenciasPeticionBien(root string, e *Expediente, data []byte) (map[string]bool, error) {
	pedidos, err := lroe.LeerPeticionesBienes(data)
	if err != nil {
		return nil, err
	}
	referencias := map[string]bool{}
	for _, p := range pedidos {
		referencias[p.Referencia()] = true
		if padre := p.Campos()["ReferenciaBienOriginal"]; padre != "" {
			referencias[padre] = true
		}
		if p.Operacion == lroe.Anulacion && p.Subcapitulo == "3.2" && e.Base != "" {
			paginas, err := paginasEn(filepath.Join(root, e.Base), e.Ejercicio, "3.2")
			if err != nil {
				return nil, err
			}
			bienes, err := lroe.LeerBienesConsultados(lroe.BienesMejora, paginas...)
			if err != nil {
				return nil, err
			}
			for _, b := range bienes {
				if b.Clave == p.Clave {
					referencias[b.Campos()["ReferenciaBienOriginal"]] = true
				}
			}
		}
	}
	delete(referencias, "")
	return referencias, nil
}

func comprobarCabeceraAcuseBien(data []byte, e *Expediente) error {
	var doc struct {
		Cabecera struct {
			Modelo, Capitulo, Subcapitulo, Operacion, Ejercicio string
			Obligado                                            struct{ NIF string } `xml:"ObligadoTributario"`
		}
	}
	if err := xml.Unmarshal(data, &doc); err != nil {
		return err
	}
	c := doc.Cabecera
	if c.Modelo != "140" || c.Capitulo != "3" || c.Subcapitulo != e.Subcapitulo || c.Operacion != e.Operacion || c.Ejercicio != e.Ejercicio || c.Obligado.NIF != e.Obligado.NIF {
		return fmt.Errorf("el acuse no corresponde al obligado, ejercicio y operación del expediente")
	}
	return nil
}
