package web

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/modelcontextprotocol/go-sdk/extensions/skills"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
)

var (
	citaDeHerramienta = regexp.MustCompile(`«([a-z][a-z0-9_]*)»`)
	citaDeFuncion     = regexp.MustCompile(`\b(kuestor|calc)\.([a-zA-Z]+)\(`)
)

// TestLosManualesSonSkillsValidasQueCitanLoQueExiste comprueba el catálogo que Kuestor sirve como skills por MCP
// (ADR 0025): cada manual es una skill válida que cabe en los límites de Claude Code, y todo lo que cita existe. En los
// manuales, una herramienta va entre comillas latinas («nombre») y un campo o un valor, entre acentos graves.
func TestLosManualesSonSkillsValidasQueCitanLoQueExiste(t *testing.T) {
	todos, err := manuales()
	if err != nil {
		t.Fatal(err)
	}
	nombres := []string{}
	for _, m := range todos {
		nombres = append(nombres, m.skill.Frontmatter.Name())
	}
	esperados := []string{"calcular", "calificar-gastos", "correcciones-lroe", "factura-recibida", "gasto-sin-factura", "iva-bizkaia", "modelo-349", "ponerse-al-dia"}
	if !slices.Equal(nombres, esperados) {
		t.Fatalf("manuales: %v, se esperaban %v", nombres, esperados)
	}

	herramientasConocidas := map[string]bool{}
	for _, h := range herramientas() {
		herramientasConocidas[h.nombre] = true
	}
	funciones := map[string]bool{}
	for objeto, miembros := range (&lectorDePrograma{}).objetos() {
		for nombre := range miembros {
			funciones[objeto+"."+nombre] = true
		}
	}
	for _, m := range todos {
		nombre := m.skill.Frontmatter.Name()
		if descripcion := m.skill.Frontmatter.Description(); descripcion == "" || len(descripcion) > 1024 {
			t.Errorf("%s: la descripción tiene que tener entre 1 y 1024 caracteres (%d)", nombre, len(descripcion))
		}
		recursos, _ := m.skill.Resources.List()
		if len(recursos) != len(m.ficheros) {
			t.Errorf("%s: el manifiesto tiene %d ficheros y se sirven %d", nombre, len(recursos), len(m.ficheros))
		}
		for _, recurso := range recursos {
			contenido, ok := m.ficheros[recurso.URI]
			if !ok {
				t.Errorf("%s: %s está en el manifiesto y no se sirve", nombre, recurso.URI)
				continue
			}
			if err := skills.VerifyResource(m.skill, recurso.URI, []byte(contenido)); err != nil {
				t.Errorf("%s: %v", recurso.URI, err)
			}
			for _, cita := range citaDeHerramienta.FindAllStringSubmatch(contenido, -1) {
				if !herramientasConocidas[cita[1]] {
					t.Errorf("%s cita «%s», que no es una herramienta", recurso.URI, cita[1])
				}
			}
			for _, cita := range citaDeFuncion.FindAllStringSubmatch(contenido, -1) {
				if !funciones[cita[1]+"."+cita[2]] {
					t.Errorf("%s cita %s.%s(), que no existe en «calcular»", recurso.URI, cita[1], cita[2])
				}
			}
		}
		if err := skills.VerifySkillMD(m.skill, []byte(m.ficheros[m.skill.URI])); err != nil {
			t.Errorf("%s: %v", nombre, err)
		}
	}
}

func TestCadaRolVeLosManualesDeLoQuePuedeHacer(t *testing.T) {
	todos, err := manuales()
	if err != nil {
		t.Fatal(err)
	}
	visibles := func(roles ...string) []string {
		estado := &acceso.Estado{}
		for _, rol := range roles {
			estado.Obligados = append(estado.Obligados, acceso.Obligado{Rol: rol})
		}
		salida := []string{}
		for _, m := range todos {
			if m.admitido(estado) {
				salida = append(salida, m.skill.Frontmatter.Name())
			}
		}
		return salida
	}
	soloLectura := []string{"calcular", "calificar-gastos", "iva-bizkaia", "ponerse-al-dia"}
	if got := visibles("lectura"); !slices.Equal(got, soloLectura) {
		t.Errorf("lectura ve %v, se esperaban %v", got, soloLectura)
	}
	if got := visibles("colaborador"); len(got) != len(todos) {
		t.Errorf("colaborador ve %v", got)
	}
	if got := visibles("lectura", "titular"); len(got) != len(todos) {
		t.Errorf("quien es titular en un obligado y lector en otro ve %v", got)
	}
	for _, m := range todos {
		if m.rol != "" && !strings.Contains(m.ficheros[m.skill.URI], "\nmetadata:\n  rol: "+m.rol+"\n") {
			t.Errorf("%s: el rol %q no sale de su SKILL.md", m.skill.Frontmatter.Name(), m.rol)
		}
	}
}

// TestUnManualMalFormadoNoSeSirve comprueba que la carga de los manuales falla, en vez de saltarse uno o servirlo a
// quien no le toca, ante cualquier manual mal formado.
func TestUnManualMalFormadoNoSeSirve(t *testing.T) {
	principal := func(frontmatter string) string { return "---\n" + frontmatter + "\n---\n# Manual\n" }
	valido := principal("name: m\ndescription: Un manual.\nmetadata:\n  rol: colaborador")
	leidos, err := leerManuales(fstest.MapFS{"manuales/m/SKILL.md": {Data: []byte(valido)}}, "manuales")
	if err != nil || len(leidos) != 1 || leidos[0].rol != "colaborador" {
		t.Fatalf("un manual válido: %+v %v", leidos, err)
	}
	for caso, ficheros := range map[string]map[string]string{
		"sin SKILL.md":             {"m/otro.md": valido},
		"sin frontmatter":          {"m/SKILL.md": "# Manual\n"},
		"frontmatter sin cerrar":   {"m/SKILL.md": "---\nname: m\ndescription: Un manual.\n"},
		"YAML roto":                {"m/SKILL.md": principal("name: [m")},
		"nombre de otra carpeta":   {"m/SKILL.md": principal("name: otro\ndescription: Un manual.")},
		"sin descripción":          {"m/SKILL.md": principal("name: m")},
		"rol desconocido":          {"m/SKILL.md": principal("name: m\ndescription: Un manual.\nmetadata:\n  rol: admin")},
		"rol vacío":                {"m/SKILL.md": principal("name: m\ndescription: Un manual.\nmetadata:\n  rol:")},
		"rol que no es texto":      {"m/SKILL.md": principal("name: m\ndescription: Un manual.\nmetadata:\n  rol: [titular]")},
		"metadata que no es mapa":  {"m/SKILL.md": principal("name: m\ndescription: Un manual.\nmetadata: titular")},
		"fichero que no es .md":    {"m/SKILL.md": valido, "m/datos.json": "{}"},
		"fichero que no es UTF-8":  {"m/SKILL.md": valido, "m/otro.md": "\xff"},
		"fichero demasiado grande": {"m/SKILL.md": valido, "m/otro.md": strings.Repeat("a", maximoFicheroDeManual+1)},
		"manual demasiado grande": {"m/SKILL.md": valido, "m/a.md": strings.Repeat("a", maximoFicheroDeManual), "m/b.md": strings.Repeat("a", maximoFicheroDeManual),
			"m/c.md": strings.Repeat("a", maximoFicheroDeManual), "m/d.md": strings.Repeat("a", maximoFicheroDeManual)},
		"subcarpeta":         {"m/SKILL.md": valido, "m/otra/SKILL.md": valido},
		"fichero sin manual": {"m/SKILL.md": valido, "suelto.md": valido},
	} {
		raiz := fstest.MapFS{}
		for ruta, contenido := range ficheros {
			raiz["manuales/"+ruta] = &fstest.MapFile{Data: []byte(contenido)}
		}
		if leidos, err := leerManuales(raiz, "manuales"); err == nil {
			t.Errorf("%s: se carga como %+v", caso, leidos)
		}
	}
}
