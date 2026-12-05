package web

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sync"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/extensions/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.yaml.in/yaml/v3"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
)

//go:embed manuales
var ficherosDeManuales embed.FS

const (
	maximoFicheroDeManual = 100 << 10
	maximoManual          = 400 << 10
)

type manual struct {
	skill    *skills.Skill
	rol      string
	ficheros map[string]string
}

func (m manual) admitido(estado *acceso.Estado) bool {
	return admite(m.rol != "", m.rol == "titular", estado)
}

var manuales = sync.OnceValues(func() ([]manual, error) { return leerManuales(ficherosDeManuales, "manuales") })

func leerManuales(raiz fs.FS, carpeta string) ([]manual, error) {
	carpetas, err := fs.ReadDir(raiz, carpeta)
	if err != nil {
		return nil, err
	}
	var salida []manual
	for _, entrada := range carpetas {
		if !entrada.IsDir() {
			return nil, fmt.Errorf("manuales: %s no es la carpeta de un manual", entrada.Name())
		}
		m, err := leerManual(raiz, path.Join(carpeta, entrada.Name()), entrada.Name())
		if err != nil {
			return nil, fmt.Errorf("manual %s: %w", entrada.Name(), err)
		}
		salida = append(salida, m)
	}
	return salida, nil
}

func leerManual(raiz fs.FS, carpeta, nombre string) (manual, error) {
	entradas, err := fs.ReadDir(raiz, carpeta)
	if err != nil {
		return manual{}, err
	}
	m := manual{ficheros: map[string]string{}}
	uriPrincipal := "skill://" + nombre + "/SKILL.md"
	var recursos []*skills.Resource
	total := 0
	for _, entrada := range entradas {
		if entrada.IsDir() || path.Ext(entrada.Name()) != ".md" {
			return manual{}, fmt.Errorf("%s: un manual solo lleva ficheros Markdown", entrada.Name())
		}
		contenido, err := fs.ReadFile(raiz, path.Join(carpeta, entrada.Name()))
		if err != nil {
			return manual{}, err
		}
		if !utf8.Valid(contenido) {
			return manual{}, fmt.Errorf("%s no es UTF-8", entrada.Name())
		}
		if len(contenido) > maximoFicheroDeManual {
			return manual{}, fmt.Errorf("%s ocupa %d bytes; el tope es %d", entrada.Name(), len(contenido), maximoFicheroDeManual)
		}
		total += len(contenido)
		uri := "skill://" + nombre + "/" + entrada.Name()
		recursos = append(recursos, &skills.Resource{URI: uri, Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(contenido)), Size: int64(len(contenido))})
		m.ficheros[uri] = string(contenido)
	}
	if total > maximoManual {
		return manual{}, fmt.Errorf("ocupa %d bytes; el tope es %d", total, maximoManual)
	}
	principal, ok := m.ficheros[uriPrincipal]
	if !ok {
		return manual{}, errors.New("falta SKILL.md")
	}
	frontmatter, err := frontmatterDe([]byte(principal))
	if err != nil {
		return manual{}, err
	}
	if frontmatter.Name() != nombre {
		return manual{}, fmt.Errorf("se llama %q y su carpeta %q", frontmatter.Name(), nombre)
	}
	if frontmatter.Description() == "" {
		return manual{}, errors.New("falta la descripción")
	}
	if metadatos, ok := frontmatter["metadata"]; ok {
		mapa, ok := metadatos.(map[string]any)
		if !ok {
			return manual{}, errors.New("metadata tiene que ser un mapa")
		}
		if rol, ok := mapa["rol"]; ok {
			if m.rol, ok = rol.(string); !ok || m.rol != "colaborador" && m.rol != "titular" {
				return manual{}, fmt.Errorf("rol %v: tiene que ser colaborador o titular", rol)
			}
		}
	}
	m.skill = &skills.Skill{URI: uriPrincipal, Frontmatter: frontmatter, Resources: skills.StaticResources(recursos...)}
	return m, nil
}

func frontmatterDe(contenido []byte) (skills.Frontmatter, error) {
	cuerpo, ok := bytes.CutPrefix(contenido, []byte("---\n"))
	if !ok {
		return nil, errors.New("SKILL.md tiene que empezar por su frontmatter entre dos líneas ---")
	}
	frontmatter, _, ok := bytes.Cut(cuerpo, []byte("\n---\n"))
	if !ok {
		return nil, errors.New("el frontmatter de SKILL.md no se cierra con ---")
	}
	var campos map[string]any
	if err := yaml.Unmarshal(frontmatter, &campos); err != nil {
		return nil, fmt.Errorf("frontmatter: %w", err)
	}
	return skills.Frontmatter(campos), nil
}

func anadirManuales(servidor *mcp.Server, estado *acceso.Estado) error {
	todos, err := manuales()
	if err != nil {
		return err
	}
	var ofrecidos []*skills.Skill
	for _, m := range todos {
		if !m.admitido(estado) {
			continue
		}
		for uri, contenido := range m.ficheros {
			servidor.AddResource(&mcp.Resource{URI: uri, Name: uri, MIMEType: "text/markdown"},
				func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
					return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: "text/markdown", Text: contenido}}}, nil
				})
		}
		ofrecidos = append(ofrecidos, m.skill)
	}
	return skills.Add(servidor, ofrecidos, &skills.ServerOptions{Limits: skills.Limits{MaxTotalSize: maximoManual}})
}
