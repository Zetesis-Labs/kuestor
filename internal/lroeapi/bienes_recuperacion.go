package lroeapi

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
)

func recuperarPreparacionBien(root string, e *Expediente, peticion []byte, semillas []*Expediente, semillaXML [][]byte) error {
	if len(semillas) != len(semillaXML) {
		return fmt.Errorf("semillas de bienes sin peticiones correspondientes")
	}
	type paso struct {
		e   *Expediente
		xml []byte
	}
	pasos := make([]paso, 0, len(semillas)+1)
	for i, semilla := range semillas {
		pasos = append(pasos, paso{semilla, semillaXML[i]})
	}
	pasos = append(pasos, paso{e, peticion})
	base, err := time.Parse(time.RFC3339, e.Momento)
	if err != nil {
		return err
	}
	base = base.Add(-5 * time.Second)
	dir := filepath.Join(root, filepath.FromSlash(CarpetaEnvios))
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	candidatos := []time.Time{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		for _, p := range pasos {
			sufijo := "-" + p.e.Nombre
			if !strings.HasSuffix(entry.Name(), sufijo) {
				continue
			}
			instante, err := time.ParseInLocation(sello, strings.TrimSuffix(entry.Name(), sufijo), base.Location())
			if err != nil {
				return fmt.Errorf("carpeta de preparación de bienes %s: %w", entry.Name(), err)
			}
			esperado, err := time.Parse(time.RFC3339, p.e.Momento)
			if err != nil {
				return err
			}
			candidato := instante.Add(-esperado.Sub(base))
			if !slices.ContainsFunc(candidatos, func(t time.Time) bool { return t.Equal(candidato) }) {
				candidatos = append(candidatos, candidato)
			}
		}
	}
	if len(candidatos) == 0 {
		return nil
	}
	if len(candidatos) != 1 {
		return fmt.Errorf("hay varias preparaciones del bien con el mismo nombre; revisa sus originales")
	}
	candidato := candidatos[0]
	type reparacion struct {
		original *Expediente
		ajustado *Expediente
		xml      []byte
		presente bool
	}
	reparaciones := make([]reparacion, 0, len(pasos))
	acreditada := false
	for _, p := range pasos {
		instante, err := time.Parse(time.RFC3339, p.e.Momento)
		if err != nil {
			return fmt.Errorf("momento de %s inválido: %w", p.e.Nombre, err)
		}
		instante = candidato.Add(instante.Sub(base))
		ajustado := *p.e
		ajustado.Momento = instante.Format(time.RFC3339)
		ajustado.carpeta = CarpetaEnvios + "/" + instante.Format(sello) + "-" + p.e.Nombre
		ruta := filepath.Join(root, filepath.FromSlash(ajustado.carpeta))
		info, err := os.Stat(ruta)
		if errors.Is(err, os.ErrNotExist) {
			reparaciones = append(reparaciones, reparacion{p.e, &ajustado, p.xml, false})
			continue
		}
		if err != nil || !info.IsDir() {
			return fmt.Errorf("carpeta %s inválida: %v", ajustado.carpeta, err)
		}
		ficha := filepath.Join(ruta, expedienteFile)
		if _, err := os.Stat(ficha); err == nil {
			actual, err := LeerExpediente(root, ajustado.carpeta)
			if err != nil {
				return err
			}
			if !mismaPreparacion(actual, &ajustado, p.xml) || actual.Obligado.NIF != ajustado.Obligado.NIF || actual.Ejercicio != ajustado.Ejercicio || actual.Subcapitulo != ajustado.Subcapitulo || !slices.EqualFunc(actual.Registros, ajustado.Registros, func(a, b Registro) bool { return a.Clave == b.Clave && a.Titulo == b.Titulo }) {
				return fmt.Errorf("%s pertenece a otra decisión", ajustado.carpeta)
			}
			acreditada = true
		} else if errors.Is(err, os.ErrNotExist) {
			data, err := os.ReadFile(filepath.Join(ruta, peticionFile))
			if err == nil {
				if archivos.DigestBytes(data) != archivos.DigestBytes(p.xml) {
					return fmt.Errorf("%s conserva otra petición", ajustado.carpeta)
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				return err
			}
		} else {
			return err
		}
		reparaciones = append(reparaciones, reparacion{p.e, &ajustado, p.xml, true})
	}
	if !acreditada {
		return fmt.Errorf("preparación parcial de bienes sin ficha que acredite su decisión; revisa los originales")
	}
	for _, r := range reparaciones {
		if r.presente {
			if _, err := conservarLote(root, r.ajustado, r.xml); err != nil {
				return err
			}
		}
		r.original.Momento, r.original.carpeta = r.ajustado.Momento, r.ajustado.carpeta
	}
	return nil
}
