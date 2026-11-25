package modelo303

import (
	"strings"
	"time"
)

type ActividadFiscal struct {
	Ejercicio int
	Principal bool
	Epigrafe  string
	FechaAlta string
	FechaBaja string
}

type FraccionamientoConcursal struct {
	Desde     string
	Hasta     string
	Previo    bool
	Posterior bool
}

type PerfilFiscalDeclarante struct {
	MarcaUsoFamiliaIVA              bool
	General                         bool
	Simplificada                    bool
	GrupoEntidades                  bool
	VivoEnBizkaia                   bool
	ActividadesSimplificadasValidas bool
	RegistroDevolucionMensual       bool
	GranEmpresa                     bool
	Hidrocarburos                   bool
	CriterioCaja                    bool
	ConcursoAcreedores              bool
	FechaAuto                       string
	Actividades                     []ActividadFiscal
}

func clonarPerfilFiscal(perfil *PerfilFiscalDeclarante) *PerfilFiscalDeclarante {
	if perfil == nil {
		return nil
	}
	copia := *perfil
	copia.Actividades = append([]ActividadFiscal(nil), perfil.Actividades...)
	return &copia
}

func fechaFiscal(texto string) (time.Time, bool) {
	fecha, err := time.Parse("02/01/2006", texto)
	return fecha, err == nil
}

func validarFraccionamiento(d Declaracion) []Incidencia {
	var incidencias []Incidencia
	desde, desdeValida := fechaFiscal(d.Fraccionamiento.Desde)
	hasta, hastaValida := fechaFiscal(d.Fraccionamiento.Hasta)
	if d.Fraccionamiento.Desde != "" && !desdeValida {
		incidencias = append(incidencias, Incidencia{"fecha_fraccionamiento", "fraccionamiento.desde", "La fecha desde debe tener formato DD/MM/AAAA"})
	}
	if d.Fraccionamiento.Hasta != "" && !hastaValida {
		incidencias = append(incidencias, Incidencia{"fecha_fraccionamiento", "fraccionamiento.hasta", "La fecha hasta debe tener formato DD/MM/AAAA"})
	}
	if desdeValida && hastaValida && desde.After(hasta) {
		incidencias = append(incidencias, Incidencia{"rango_fraccionamiento", "fraccionamiento", "La fecha desde no puede ser posterior a la fecha hasta"})
	}
	return incidencias
}

func limitesPeriodo303(ejercicio int, periodo string) (time.Time, time.Time, bool) {
	if ejercicio < 1 || ejercicio > 9999 {
		return time.Time{}, time.Time{}, false
	}
	if len(periodo) == 2 && periodo[1] == 'M' && periodo[0] >= '1' && periodo[0] <= '9' {
		mes := time.Month(periodo[0] - '0')
		inicio := time.Date(ejercicio, mes, 1, 0, 0, 0, 0, time.UTC)
		return inicio, inicio.AddDate(0, 1, 0).AddDate(0, 0, -1), true
	}
	if len(periodo) == 3 && periodo[2] == 'M' && periodo[:2] >= "10" && periodo[:2] <= "12" {
		mes := time.Month((periodo[0]-'0')*10 + periodo[1] - '0')
		inicio := time.Date(ejercicio, mes, 1, 0, 0, 0, 0, time.UTC)
		return inicio, inicio.AddDate(0, 1, 0).AddDate(0, 0, -1), true
	}
	if len(periodo) == 2 && periodo[1] == 'T' && periodo[0] >= '1' && periodo[0] <= '4' {
		mes := time.Month(1 + 3*(periodo[0]-'1'))
		inicio := time.Date(ejercicio, mes, 1, 0, 0, 0, 0, time.UTC)
		return inicio, inicio.AddDate(0, 3, 0).AddDate(0, 0, -1), true
	}
	return time.Time{}, time.Time{}, false
}

func esNIFEntidad(nif string) bool {
	return len(nif) == 9 && strings.ContainsRune("ABCDEFGHJNPQRSUVW", rune(nif[0]))
}

func validarPerfilFiscal303(d Declaracion, perfil PerfilFiscalDeclarante, resumen bool) ResultadoValidacionFiscal {
	var r ResultadoValidacionFiscal
	errorFiscal := func(codigo, campo, mensaje string) { r.Errores = append(r.Errores, Incidencia{codigo, campo, mensaje}) }
	avisoFiscal := func(codigo, campo, mensaje string) { r.Avisos = append(r.Avisos, Incidencia{codigo, campo, mensaje}) }
	if !perfil.MarcaUsoFamiliaIVA {
		errorFiscal("aviso.informarDatosEspecificos", "perfil.marcaUsoFamiliaIVA", "Para poder continuar con la declaración es necesario que acceda al declarante y complete los datos específicos correspondientes al modelo que se encuentran en dicha pestaña.")
	}
	if perfil.Simplificada && !perfil.VivoEnBizkaia {
		errorFiscal("error.vivo.bizkaia", "perfil.vivoEnBizkaia", "Para presentar una declaración simplificada debe tener el domicilio fiscal en Bizkaia")
	}
	if perfil.Simplificada || perfil.GrupoEntidades {
		errorFiscal("mensaje.error.validar.modelos", "perfil.regimen", "No corresponde el modelo de la declaración con la situación tributaria del declarante.")
	}
	if perfil.GrupoEntidades && strings.Contains(d.Periodo, "T") {
		errorFiscal("errorCrearDeclaracionModelosPeriodos_grupoEntidades", "periodo", "Para declarantes con modalidad de declaración \"Grupo de entidades\", el periodo no puede ser trimestral.")
	} else if perfil.Simplificada && strings.Contains(d.Periodo, "M") {
		errorFiscal("errorCrearDeclaracionModelosPeriodos_simplificada", "periodo", "La modalidad simplificada no puede presentar un período mensual")
	} else if perfil.General {
		switch {
		case d.Periodo == "4T":
			errorFiscal("errorCrearDeclaracionModelosPeriodos_general", "periodo", "Para declarantes con modalidad de declaración \"General\", el periodo no puede ser el 4º trimestre.")
		case d.Periodo == "12M" && !perfil.RegistroDevolucionMensual && !perfil.Hidrocarburos:
			errorFiscal("errorCrearDeclaracionModelosPeriodos_generalNoRdm", "periodo", "Para declarantes con modalidad de declaración \"General\" NO inscritos en RDM, el periodo no puede ser Diciembre.")
		case (perfil.RegistroDevolucionMensual || perfil.Hidrocarburos || perfil.GranEmpresa) && strings.Contains(d.Periodo, "T"):
			errorFiscal("errorCrearDeclaracionModelosPeriodos_generalRdmGranEmpr", "periodo", "Para declarantes con modalidad de declaración \"General\" inscritos en RDM o que sean Gran empresa, el periodo no puede ser trimestral.")
		case !perfil.RegistroDevolucionMensual && !perfil.Hidrocarburos && !perfil.GranEmpresa && !perfil.ConcursoAcreedores && strings.Contains(d.Periodo, "M"):
			errorFiscal("errorCrearDeclaracionModelosPeriodos_generalNoRdmGranEmprConcursoAcre", "periodo", "Para declarantes con modalidad de declaración \"General\" NO inscritos en RDM ni que sean Gran empresa ni estén En concurso de acreedores, el periodo no puede ser mensual.")
		case !perfil.RegistroDevolucionMensual && !perfil.Hidrocarburos && !perfil.GranEmpresa && perfil.ConcursoAcreedores:
			fechaAuto, fechaValida := fechaFiscal(perfil.FechaAuto)
			inicioPeriodo, finPeriodo, periodoValido := limitesPeriodo303(d.Ejercicio, d.Periodo)
			if fechaValida && periodoValido {
				if fechaAuto.After(finPeriodo) && strings.Contains(d.Periodo, "M") {
					errorFiscal("errorCrearDeclaracionModelosPeriodos_generalAnterioresAuto", "periodo", "Para declarantes con modalidad de declaración \"General\", para declaraciones anteriores a la fecha del auto, el periodo no puede ser mensual.")
				} else if !fechaAuto.After(inicioPeriodo) && strings.Contains(d.Periodo, "T") {
					errorFiscal("errorCrearDeclaracionModelosPeriodos_generalPosterioresAuto", "periodo", "Para declarantes con modalidad de declaración \"General\", para declaraciones posteriores a la fecha del auto, el periodo no puede ser trimestral.")
				}
			}
		}
	}
	fechaAuto, fechaAutoValida := fechaFiscal(perfil.FechaAuto)
	inicioPeriodo, finPeriodo, periodoValido := limitesPeriodo303(d.Ejercicio, d.Periodo)
	fraccion := d.Fraccionamiento
	fechasFraccion := fraccion.Desde != "" || fraccion.Hasta != ""
	mensajeFechas := "Las fechas de fraccionamiento de la declaración no concuerdan con la fecha de auto que actualmente tiene el declarante"
	if perfil.ConcursoAcreedores {
		if !fechaAutoValida {
			errorFiscal("fecha_auto_invalida", "perfil.fechaAuto", "Falta una fecha de auto válida para el concurso de acreedores")
		} else if periodoValido && !fechaAuto.Before(inicioPeriodo) && !fechaAuto.After(finPeriodo) {
			if !fechasFraccion {
				errorFiscal("error.no.fracccionamiento.concursal", "concurso.acreedores", "Esta declaración no tiene datos de fraccionamiento concursal, pero según los datos actuales del declarante, tiene que ser fraccionada. Deberá realizar una nueva declaración correspondiente a este período.")
			} else if fraccion.Previo {
				hasta, ok := fechaFiscal(fraccion.Hasta)
				if !ok || !hasta.Equal(fechaAuto.AddDate(0, 0, -1)) {
					avisoFiscal("aviso.fechas.fraccionamiento.fecha.auto.no.concuerdan", "fecha.auto", mensajeFechas+". ¿Desea continuar?")
				}
			} else if fraccion.Posterior {
				desde, ok := fechaFiscal(fraccion.Desde)
				if !ok || !desde.Equal(fechaAuto) {
					avisoFiscal("aviso.fechas.fraccionamiento.fecha.auto.no.concuerdan", "fecha.auto", mensajeFechas+". ¿Desea continuar?")
				}
			}
		} else if fechasFraccion {
			errorFiscal("aviso.fechas.fraccionamiento.fecha.auto.no.concuerdan.resumen", "fecha.auto", mensajeFechas)
		}
	} else if fechasFraccion {
		errorFiscal("aviso.fechas.fraccionamiento.fecha.auto.no.concuerdan.resumen", "perfil.regimen", mensajeFechas)
	}
	var principal *ActividadFiscal
	for i := range perfil.Actividades {
		if perfil.Actividades[i].Principal && perfil.Actividades[i].Ejercicio == d.Ejercicio {
			principal = &perfil.Actividades[i]
			break
		}
	}
	if principal == nil {
		errorFiscal("errorSinActividadPrincipal", "actividadPrincipal", "Debe especificar la actividad principal en el declarante para el ejercicio seleccionado")
		return r
	}
	erroresAntesDeActividad := len(r.Errores)
	if esNIFEntidad(d.Declarante.NIF) && strings.HasPrefix(principal.Epigrafe, "2") {
		errorFiscal("error.actividad.NIF", "actividadPrincipal", "Una persona jurídica o una entidad en atribución de rentas no puede ejercer una actividad profesional (sección 2 del IAE). Debe señalar una actividad principal compatible con su naturaleza.")
	}
	inicio, fin, periodoValido := limitesPeriodo303(d.Ejercicio, d.Periodo)
	if alta, ok := fechaFiscal(principal.FechaAlta); ok && periodoValido {
		if alta.After(fin) {
			errorFiscal("error.actividad.principal.no.activa", "actividadPrincipal", "La actividad principal no está activa en el periodo de la declaración")
		}
		if baja, ok := fechaFiscal(principal.FechaBaja); ok && baja.Before(inicio) {
			alternativas := 0
			for _, actividad := range perfil.Actividades {
				if actividad.Principal {
					continue
				}
				otraAlta, okAlta := fechaFiscal(actividad.FechaAlta)
				otraBaja, okBaja := fechaFiscal(actividad.FechaBaja)
				if (!okAlta || !otraAlta.After(fin)) && (!okBaja || !otraBaja.Before(inicio)) {
					alternativas++
				}
			}
			if alternativas == 1 {
				avisoFiscal("aviso.una.actividad", "actividadPrincipal", "aviso.una.actividad")
			} else if alternativas > 1 {
				errorFiscal("error.mas.de.una.actividad", "actividadPrincipal", "Si tiene actividades de alta, no se puede considerar principal una actividad que ya está de baja, debe seleccionar como principal una actividad que esté activa para el ejercicio seleccionado.")
			}
		}
	}
	if len(r.Errores) == erroresAntesDeActividad && perfil.Simplificada && !perfil.ActividadesSimplificadasValidas {
		errorFiscal("error.no.hay.al.menos.una.actividad.simpli.valida", "actividades", "Para hacer simplificada es necesario haber tenido de alta durante el ejercicio al menos una actividad sujeta a régimen simplificado.")
	}
	_ = resumen
	return r
}
