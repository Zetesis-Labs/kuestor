package intracomunitarias

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/nucleo/importes"
	"github.com/Zetesis-Labs/kuestor/modelos/modelo349"
)

type DatosModelo struct {
	Sustitutiva        bool                     `json:"sustitutiva"`
	ReferenciaAnterior string                   `json:"referencia_anterior"`
	Motivo             string                   `json:"motivo"`
	Operaciones        []OperacionAdicional     `json:"operaciones"`
	Rectificaciones    []RectificacionAdicional `json:"rectificaciones"`
}

type OperadorModelo struct {
	Pais   string `json:"pais"`
	NIFIVA string `json:"nif_iva"`
	Nombre string `json:"nombre"`
}

type DatosOperacion struct {
	ClaveOperacion string          `json:"clave_operacion"`
	Operador       OperadorModelo  `json:"operador"`
	BaseCentimos   int64           `json:"base_centimos"`
	Sustituto      *OperadorModelo `json:"sustituto,omitempty"`
}

type OperacionAdicional struct {
	ID     string         `json:"id"`
	Datos  DatosOperacion `json:"datos"`
	Fuente string         `json:"fuente"`
}

type RectificacionAdicional struct {
	ID            string         `json:"id"`
	Periodo       Periodo        `json:"periodo"`
	Original      DatosOperacion `json:"original"`
	Rectificada   DatosOperacion `json:"rectificada"`
	PorImporte    bool           `json:"por_importe"`
	PorOtrosDatos bool           `json:"por_otros_datos"`
	Fuente        string         `json:"fuente"`
}

func periodoModelo(p Periodo) string {
	if strings.HasSuffix(p.Codigo, "T") {
		return p.Codigo
	}
	mes, err := strconv.Atoi(p.Codigo)
	if err != nil || mes < 1 || mes > 12 {
		return ""
	}
	if p.BimestreTruncado {
		return strconv.Itoa(mes) + "B"
	}
	return strconv.Itoa(mes) + "M"
}

func operadorModelo(o OperadorModelo) modelo349.Operador {
	pais := strings.ToUpper(strings.TrimSpace(o.Pais))
	nif := strings.ToUpper(strings.TrimSpace(o.NIFIVA))
	return modelo349.Operador{Pais: pais, NIF: strings.TrimPrefix(nif, pais), Nombre: strings.TrimSpace(o.Nombre)}
}

func operacionModelo(o DatosOperacion) modelo349.Operacion {
	resultado := modelo349.Operacion{Operador: operadorModelo(o.Operador), Clave: strings.ToUpper(strings.TrimSpace(o.ClaveOperacion)), Base: modelo349.Centimos(o.BaseCentimos)}
	if o.Sustituto != nil {
		sustituto := operadorModelo(*o.Sustituto)
		resultado.Sustituto = &sustituto
	}
	return resultado
}

// PrepararModelo adapta las fuentes confirmadas de Kuestor al paquete fiscal y conserva todos sus bloqueos.
func PrepararModelo(b Borrador, decl Declarante, extra DatosModelo) (modelo349.Declaracion, []Aviso) {
	avisos := []Aviso{}
	bloqueoExplicado := false
	for _, aviso := range b.Avisos {
		bloqueoExplicado = bloqueoExplicado || aviso.Bloquea
		if extra.Sustitutiva && aviso.Codigo == "declaracion_previa_no_descartada" {
			continue
		}
		avisos = append(avisos, aviso)
	}
	agregar := func(codigo, registro, mensaje string) {
		avisos = append(avisos, Aviso{Codigo: codigo, RegistroID: registro, Mensaje: mensaje, Bloquea: true})
	}
	agregarAusente := func(codigo, mensaje string) {
		for _, aviso := range avisos {
			if aviso.Codigo == codigo && aviso.Bloquea {
				return
			}
		}
		agregar(codigo, "", mensaje)
	}
	if b.Bloqueado && !bloqueoExplicado {
		agregar("borrador_bloqueado", "", "El borrador tiene un bloqueo sin detalle; vuelve a prepararlo")
	}
	if !periodoValido(b.Periodo) {
		agregarAusente("periodo_invalido", "El período no es válido o falta acreditar la periodicidad trimestral")
	}
	if !extra.Sustitutiva && !b.Periodo.DeclaracionNoPresentada {
		agregarAusente("declaracion_previa_no_descartada", "Confirma que no hay una declaración presentada para este período")
	}
	if extra.Sustitutiva && (strings.TrimSpace(extra.ReferenciaAnterior) == "" || strings.TrimSpace(extra.Motivo) == "") {
		agregar("sustitutiva_sin_antecedente", "", "La sustitutiva necesita la referencia de la declaración anterior y un motivo documentado")
	}
	if !telefono.MatchString(strings.TrimSpace(decl.Telefono)) {
		agregar("telefono_contacto_invalido", "", "El teléfono de contacto necesita nueve cifras")
	}
	if strings.TrimSpace(decl.Contacto) == "" {
		agregar("contacto_faltante", "", "Falta la persona de contacto")
	}
	var totalLibro importes.Cents
	for _, o := range b.Operaciones {
		if o.Base <= 0 {
			agregar("base_libro_invalida", "", "El saldo agrupado del libro debe ser positivo; revisa las rectificaciones")
		}
		total, cabe := sumar(totalLibro, o.Base)
		if !cabe {
			agregar("total_fuera_de_rango", "", "La suma del libro excede el rango de céntimos exactos")
			break
		}
		totalLibro = total
	}
	if totalLibro != b.Total {
		agregar("total_discrepante", "", "El total del borrador difiere de sus operaciones")
	}
	identificadores := map[string]bool{}
	validarFuente := func(id, fuente string) {
		id = strings.TrimSpace(id)
		if id == "" {
			agregar("identificador_adicional_invalido", id, "Falta el identificador de la entrada adicional")
		}
		if identificadores[id] {
			agregar("identificador_adicional_duplicado", id, "El identificador adicional debe ser único entre operaciones y rectificaciones")
		}
		identificadores[id] = true
		if strings.TrimSpace(fuente) == "" {
			agregar("fuente_adicional_faltante", id, "Falta identificar el documento que respalda la entrada adicional")
		}
	}
	d := modelo349.Declaracion{Ejercicio: b.Periodo.Ejercicio, Periodo: periodoModelo(b.Periodo), Declarante: modelo349.Declarante{
		NIF: strings.ToUpper(strings.TrimSpace(decl.NIF)), NombreCompleto: strings.TrimSpace(decl.Nombre), Telefono: strings.TrimSpace(decl.Telefono),
		Contacto: &modelo349.Persona{NombreCompleto: strings.TrimSpace(decl.Contacto), Telefono: strings.TrimSpace(decl.Telefono)},
	}, Modalidad: modelo349.Modalidad{Sustitutiva: extra.Sustitutiva, NumeroAnterior: strings.TrimSpace(extra.ReferenciaAnterior)}}
	if b.Periodo.BimestreTruncado {
		d.CambioPeriodo = "X"
	}
	grupos := map[string]modelo349.Operacion{}
	agregarOperacion := func(o modelo349.Operacion, id string) {
		clave := o.Operador.Pais + "|" + o.Operador.NIF + "|" + o.Clave
		if o.Sustituto != nil {
			clave += "|" + o.Sustituto.Pais + "|" + o.Sustituto.NIF
		}
		if previa, existe := grupos[clave]; existe {
			if previa.Operador.Nombre != o.Operador.Nombre || previa.Sustituto != nil && o.Sustituto != nil && previa.Sustituto.Nombre != o.Sustituto.Nombre {
				agregar("nombre_inconsistente", id, "El mismo operador figura con nombres distintos")
				return
			}
			suma, ok := sumar(importes.Cents(previa.Base), importes.Cents(o.Base))
			if !ok {
				agregar("base_fuera_de_rango", id, "La suma excede el rango de céntimos exactos")
				return
			}
			previa.Base = modelo349.Centimos(suma)
			grupos[clave] = previa
		} else {
			grupos[clave] = o
		}
	}
	for _, o := range b.Operaciones {
		agregarOperacion(operacionModelo(DatosOperacion{ClaveOperacion: o.ClaveOperacion, Operador: OperadorModelo{Pais: o.Pais, NIFIVA: o.NIFIVA, Nombre: o.Nombre}, BaseCentimos: int64(o.Base)}), "")
	}
	for _, o := range extra.Operaciones {
		validarFuente(o.ID, o.Fuente)
		if o.Datos.BaseCentimos <= 0 {
			agregar("base_adicional_invalida", o.ID, "La base de una operación adicional debe ser positiva; los abonos de períodos anteriores se registran como rectificaciones")
			continue
		}
		agregarOperacion(operacionModelo(o.Datos), o.ID)
	}
	claves := make([]string, 0, len(grupos))
	for clave := range grupos {
		claves = append(claves, clave)
	}
	slices.Sort(claves)
	for _, clave := range claves {
		d.Operaciones = append(d.Operaciones, grupos[clave])
	}
	rectificaciones := map[string]RectificacionAdicional{}
	for _, r := range extra.Rectificaciones {
		validarFuente(r.ID, r.Fuente)
		referencia := r.Periodo
		referencia.TrimestralAcreditado = strings.HasSuffix(referencia.Codigo, "T")
		if !periodoValido(referencia) {
			agregar("periodo_rectificado_invalido", r.ID, "El período rectificado debe identificar un mes, trimestre o bimestre válido")
		}
		rectificaciones[strings.TrimSpace(r.ID)] = r
		d.Rectificaciones = append(d.Rectificaciones, modelo349.Rectificacion{Ejercicio: r.Periodo.Ejercicio, Periodo: periodoModelo(r.Periodo), Original: operacionModelo(r.Original), Rectificada: operacionModelo(r.Rectificada), PorImporte: r.PorImporte, PorOtrosDatos: r.PorOtrosDatos, BaseRectificada: modelo349.Importe{Centimos: modelo349.Centimos(r.Rectificada.BaseCentimos), Presente: true}})
	}
	importesVinculados := map[string]importes.Cents{}
	for _, v := range b.RectificacionesLROE {
		r, existe := rectificaciones[v.RectificacionID]
		if !existe {
			agregar("rectificacion_no_encontrada", v.RegistroID, "No existe la rectificación adicional vinculada al abono")
			continue
		}
		if !mismaDeclaracion(v.Periodo, r.Periodo) {
			agregar("rectificacion_periodo_discrepante", v.RegistroID, "El período original del abono difiere de su rectificación")
		}
		original := operacionModelo(r.Original)
		if original.Operador.Pais != v.Operacion.Pais || original.Operador.NIF != strings.TrimPrefix(v.Operacion.NIFIVA, v.Operacion.Pais) || original.Clave != v.Operacion.ClaveOperacion {
			agregar("rectificacion_operador_discrepante", v.RegistroID, "El operador o clave del abono difiere de la operación original")
		}
		suma, cabe := sumar(importesVinculados[v.RectificacionID], v.Operacion.Base)
		if !cabe {
			agregar("base_fuera_de_rango", v.RegistroID, "Los abonos vinculados exceden el rango de céntimos exactos")
			continue
		}
		importesVinculados[v.RectificacionID] = suma
	}
	for id, importe := range importesVinculados {
		r := rectificaciones[id]
		diferencia, cabe := sumar(importes.Cents(r.Rectificada.BaseCentimos), -importes.Cents(r.Original.BaseCentimos))
		if r.Original.BaseCentimos < 0 || r.Rectificada.BaseCentimos < 0 || !cabe || diferencia != importe {
			agregar("rectificacion_importe_discrepante", id, "La diferencia entre las bases original y rectificada no coincide con los abonos vinculados")
		}
	}
	preparada, err := modelo349.Preparar(d)
	if err != nil {
		agregar("totales_invalidos", "", err.Error())
	} else {
		d = preparada
	}
	for _, incidencia := range modelo349.Validar(d) {
		agregar("modelo349_"+incidencia.Codigo, "", fmt.Sprintf("%s: %s", incidencia.Campo, incidencia.Mensaje))
	}
	return d, avisos
}
