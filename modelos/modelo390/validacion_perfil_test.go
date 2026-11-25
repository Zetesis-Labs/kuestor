package modelo390

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestPerfilFiscalAnual390(t *testing.T) {
	base := func() Declaracion {
		return Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "B12345678"}, Porcentajes: map[string]Milesimas{"88": 100000}, Casillas: map[string]Importe{}, Marcas: map[string]bool{}}
	}
	perfil := func() PerfilFiscalDeclarante {
		return PerfilFiscalDeclarante{MarcaUsoFamiliaIVA: true, General: true, VivoEnBizkaia: true, Actividades: []ActividadFiscal{{Ejercicio: 2025, Principal: true, Epigrafe: "161410"}}}
	}
	for _, caso := range []struct {
		nombre  string
		ajustar func(*Declaracion, *PerfilFiscalDeclarante)
		codigo  string
	}{
		{"general", func(*Declaracion, *PerfilFiscalDeclarante) {}, ""},
		{"sin datos IVA", func(_ *Declaracion, p *PerfilFiscalDeclarante) { p.MarcaUsoFamiliaIVA = false }, "aviso.informarDatosEspecificos"},
		{"simplificada", func(_ *Declaracion, p *PerfilFiscalDeclarante) { p.General = false; p.Simplificada = true }, "mensaje.error.validar.modelos"},
		{"sin actividad principal", func(_ *Declaracion, p *PerfilFiscalDeclarante) { p.Actividades = nil }, "errorSinActividadPrincipal"},
		{"actividad posterior", func(_ *Declaracion, p *PerfilFiscalDeclarante) { p.Actividades[0].FechaAlta = "01/01/2026" }, "error.actividad.principal.no.activa"},
		{"jurídico profesional", func(_ *Declaracion, p *PerfilFiscalDeclarante) { p.Actividades[0].Epigrafe = "261410" }, "error.actividad.NIF"},
		{"K profesional", func(d *Declaracion, p *PerfilFiscalDeclarante) {
			d.Declarante.NIF = "K12345678"
			p.Actividades[0].Epigrafe = "261410"
		}, ""},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			d, p := base(), perfil()
			caso.ajustar(&d, &p)
			r := EvaluarFiscal(d, ContextoValidacionFiscal{Perfil: &p})
			encontrado := false
			for _, incidencia := range r.Errores {
				if incidencia.Codigo == caso.codigo {
					encontrado = true
				}
			}
			if (caso.codigo == "" && len(r.Errores) != 0) || (caso.codigo != "" && !encontrado) {
				t.Fatalf("perfil %s: errores %+v", caso.nombre, r.Errores)
			}
		})
	}
}

func TestPerfilFiscal390CoincideConMensajesJava(t *testing.T) {
	f, err := os.Open(filepath.Join("..", "..", "scripts", "bila", "testdata", "validaciones390-java.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	type esperado struct{ errores, avisos []string }
	esperados := map[string]esperado{}
	for _, fila := range filas[1:] {
		if fila[1] == "perfil" {
			e := esperados[fila[0]]
			if fila[2] == "error" {
				e.errores = append(e.errores, fila[3])
			} else if fila[2] == "aviso" {
				e.avisos = append(e.avisos, fila[3])
			}
			esperados[fila[0]] = e
		}
	}
	for nombre, esperado := range esperados {
		d := Declaracion{Ejercicio: 2025, Periodo: "0A", Declarante: Declarante{NIF: "B12345678"}, Porcentajes: map[string]Milesimas{"88": 100000}}
		perfil := PerfilFiscalDeclarante{MarcaUsoFamiliaIVA: true, General: true, VivoEnBizkaia: true, Actividades: []ActividadFiscal{{Ejercicio: 2025, Principal: true, Epigrafe: "161410"}}}
		switch nombre {
		case "perfil_simplificada":
			perfil.General = false
			perfil.Simplificada = true
		case "perfil_simplificada_juridico_profesional":
			perfil.General = false
			perfil.Simplificada = true
			perfil.Actividades[0].Epigrafe = "261410"
		case "perfil_simplificada_alta_posterior":
			perfil.General = false
			perfil.Simplificada = true
			perfil.Actividades[0].FechaAlta = "01/01/2026"
		case "perfil_sin_actividad":
			perfil.Actividades = nil
		case "perfil_sin_datos_iva":
			perfil.MarcaUsoFamiliaIVA = false
		case "perfil_grupo":
			perfil.GrupoEntidades = true
		case "perfil_alta_posterior":
			perfil.Actividades[0].FechaAlta = "01/01/2026"
		case "perfil_juridico_profesional":
			perfil.Actividades[0].Epigrafe = "261410"
		case "perfil_k_profesional":
			d.Declarante.NIF = "K12345678"
			perfil.Actividades[0].Epigrafe = "261410"
		case "perfil_baja_una_alternativa", "perfil_baja_dos_alternativas":
			perfil.Actividades[0].FechaAlta = "01/01/2020"
			perfil.Actividades[0].FechaBaja = "31/12/2024"
			alternativas := 1
			if nombre == "perfil_baja_dos_alternativas" {
				alternativas = 2
			}
			for i := 0; i < alternativas; i++ {
				perfil.Actividades = append(perfil.Actividades, ActividadFiscal{Ejercicio: 2025, Epigrafe: "161410", FechaAlta: "01/01/2025"})
			}
		case "perfil_concurso_sin_fraccion", "perfil_concurso_previo_valido", "perfil_concurso_previo_erroneo", "perfil_concurso_posterior_erroneo":
			perfil.ConcursoAcreedores = true
			perfil.FechaAuto = "15/02/2025"
			switch nombre {
			case "perfil_concurso_previo_valido":
				d.Fraccionamiento = FraccionamientoConcursal{Desde: "01/01/2025", Hasta: "14/02/2025", Previo: true}
			case "perfil_concurso_previo_erroneo":
				d.Fraccionamiento = FraccionamientoConcursal{Desde: "01/01/2025", Hasta: "13/02/2025", Previo: true}
			case "perfil_concurso_posterior_erroneo":
				d.Fraccionamiento = FraccionamientoConcursal{Desde: "16/02/2025", Hasta: "31/12/2025", Posterior: true}
			}
		case "perfil_anual_valido":
		default:
			t.Fatalf("perfil Java %q sin entrada Go", nombre)
		}
		resultado := EvaluarFiscal(d, ContextoValidacionFiscal{Perfil: &perfil})
		var mensajes []string
		for _, e := range resultado.Errores {
			mensajes = append(mensajes, e.Mensaje)
		}
		var avisos []string
		for _, aviso := range resultado.Avisos {
			avisos = append(avisos, aviso.Mensaje)
		}
		if !reflect.DeepEqual(mensajes, esperado.errores) || !reflect.DeepEqual(avisos, esperado.avisos) {
			t.Errorf("%s: Go errores %q avisos %q; Java errores %q avisos %q", nombre, mensajes, avisos, esperado.errores, esperado.avisos)
		}
	}
}
