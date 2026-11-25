package modelo390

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

func fechaPerfil390(texto string) (time.Time, bool) {
	fecha, err := time.Parse("02/01/2006", texto)
	return fecha, err == nil
}

func nifEntidad390(nif string) bool {
	return len(nif) == 9 && strings.ContainsRune("ABCDEFGHJNPQRSUVW", rune(nif[0]))
}

func validarPerfilFiscal390(d Declaracion, p PerfilFiscalDeclarante, resumen bool) ResultadoValidacionFiscal {
	var r ResultadoValidacionFiscal
	errorFiscal := func(codigo, campo, mensaje string) { r.Errores = append(r.Errores, Incidencia{codigo, campo, mensaje}) }
	avisoFiscal := func(codigo, campo, mensaje string) { r.Avisos = append(r.Avisos, Incidencia{codigo, campo, mensaje}) }
	if !p.MarcaUsoFamiliaIVA {
		errorFiscal("aviso.informarDatosEspecificos", "perfil.marcaUsoFamiliaIVA", "Para poder continuar con la declaración es necesario que acceda al declarante y complete los datos específicos correspondientes al modelo que se encuentran en dicha pestaña.")
	}
	if p.Simplificada && !p.VivoEnBizkaia {
		errorFiscal("error.vivo.bizkaia", "perfil.vivoEnBizkaia", "La simplificada exige domicilio fiscal en Bizkaia")
	}
	if p.Simplificada {
		errorFiscal("mensaje.error.validar.modelos", "perfil.regimen", "No corresponde el modelo de la declaración con la situación tributaria del declarante.")
	}
	var principal *ActividadFiscal
	for i := range p.Actividades {
		if p.Actividades[i].Principal && p.Actividades[i].Ejercicio == d.Ejercicio {
			principal = &p.Actividades[i]
			break
		}
	}
	if principal == nil {
		errorFiscal("errorSinActividadPrincipal", "perfil.actividades", "Debe especificar la actividad principal en el declarante para el ejercicio seleccionado")
		return r
	}
	actividadInvalida := false
	if nifEntidad390(d.Declarante.NIF) && strings.HasPrefix(principal.Epigrafe, "2") {
		errorFiscal("error.actividad.NIF", "perfil.actividades", "Una persona jurídica o una entidad en atribución de rentas no puede ejercer una actividad profesional (sección 2 del IAE). Debe señalar una actividad principal compatible con su naturaleza.")
		actividadInvalida = true
	}
	inicio := time.Date(d.Ejercicio, 1, 1, 0, 0, 0, 0, time.UTC)
	fin := inicio.AddDate(1, 0, -1)
	if alta, ok := fechaPerfil390(principal.FechaAlta); ok && alta.After(fin) {
		errorFiscal("error.actividad.principal.no.activa", "perfil.actividades", "La actividad principal no está activa en el periodo de la declaración")
		actividadInvalida = true
	}
	if baja, ok := fechaPerfil390(principal.FechaBaja); ok && baja.Before(inicio) {
		alternativas := 0
		for _, actividad := range p.Actividades {
			if actividad.Principal || actividad.Ejercicio != d.Ejercicio {
				continue
			}
			alta, hayAlta := fechaPerfil390(actividad.FechaAlta)
			baja, hayBaja := fechaPerfil390(actividad.FechaBaja)
			if (!hayAlta || !alta.After(fin)) && (!hayBaja || !baja.Before(inicio)) {
				alternativas++
			}
		}
		if alternativas == 1 {
			avisoFiscal("aviso.una.actividad", "perfil.actividades", "aviso.una.actividad")
		} else if alternativas > 1 {
			errorFiscal("error.mas.de.una.actividad", "perfil.actividades", "Si tiene actividades de alta, no se puede considerar principal una actividad que ya está de baja, debe seleccionar como principal una actividad que esté activa para el ejercicio seleccionado.")
			actividadInvalida = true
		}
	}
	if p.Simplificada && !p.ActividadesSimplificadasValidas && !actividadInvalida {
		errorFiscal("error.no.hay.al.menos.una.actividad.simpli.valida", "perfil.actividades", "Para hacer simplificada es necesario haber tenido de alta durante el ejercicio al menos una actividad sujeta a régimen simplificado.")
	}
	f := d.Fraccionamiento
	fechas := f.Desde != "" || f.Hasta != ""
	if p.ConcursoAcreedores {
		auto, ok := fechaPerfil390(p.FechaAuto)
		if !ok {
			errorFiscal("fecha.auto.invalida", "perfil.fechaAuto", "Fecha del auto concursal inválida")
		} else if !auto.Before(inicio) && !auto.After(fin) {
			if !fechas {
				errorFiscal("error.no.fracccionamiento.concursal", "perfil.fraccionamiento", "Esta declaración no tiene datos de fraccionamiento concursal, pero según los datos actuales del declarante, tiene que ser fraccionada. Deberá realizar una nueva declaración correspondiente a este período.")
			} else if f.Previo {
				hasta, valido := fechaPerfil390(f.Hasta)
				if !valido || !hasta.Equal(auto.AddDate(0, 0, -1)) {
					codigo := "aviso.fechas.fraccionamiento.fecha.auto.no.concuerdan"
					if resumen {
						codigo += ".resumen"
					}
					avisoFiscal(codigo, "perfil.fraccionamiento.hasta", "Las fechas de fraccionamiento de la declaración no concuerdan con la fecha de auto que actualmente tiene el declarante. ¿Desea continuar?")
				}
			} else if f.Posterior {
				desde, valido := fechaPerfil390(f.Desde)
				if !valido || !desde.Equal(auto) {
					codigo := "aviso.fechas.fraccionamiento.fecha.auto.no.concuerdan"
					if resumen {
						codigo += ".resumen"
					}
					avisoFiscal(codigo, "perfil.fraccionamiento.desde", "Las fechas de fraccionamiento de la declaración no concuerdan con la fecha de auto que actualmente tiene el declarante. ¿Desea continuar?")
				}
			}
		} else if fechas {
			errorFiscal("aviso.fechas.fraccionamiento.fecha.auto.no.concuerdan.resumen", "perfil.fraccionamiento", "Fechas concursales fuera del ejercicio")
		}
	} else if fechas {
		errorFiscal("aviso.fechas.fraccionamiento.fecha.auto.no.concuerdan.resumen", "perfil.fraccionamiento", "Fraccionamiento sin concurso")
	}
	return r
}
