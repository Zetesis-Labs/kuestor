package instancia

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Zetesis-Labs/kuestor/internal/arbol"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

// Alta identifica un obligado nuevo; el territorio vacío es Bizkaia.
type Alta struct {
	Territorio string
	NIF        string
	Nombre     string
	Apellido1  string
	Apellido2  string
}

// ErrObligadoExiste se devuelve al dar de alta un NIF que ya está en ese territorio.
var ErrObligadoExiste = errors.New("el obligado ya existe")

// CrearObligado da de alta un obligado sin archivo previo y registra el árbol mínimo con el que la cáscara puede
// servirlo desde la primera petición.
func (s *Servicio) CrearObligado(ctx context.Context, alta Alta) (consultas.Obligado, error) {
	alta.NIF, alta.Nombre = strings.ToUpper(strings.TrimSpace(alta.NIF)), strings.TrimSpace(alta.Nombre)
	if alta.Territorio == "" {
		alta.Territorio = "bizkaia"
	}
	if alta.NIF == "" || alta.Nombre == "" {
		return consultas.Obligado{}, fmt.Errorf("un obligado necesita NIF y nombre")
	}
	obligado, err := s.BD.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: alta.Territorio,
		Nif: alta.NIF, Nombre: alta.Nombre, Apellido1: strings.TrimSpace(alta.Apellido1), Apellido2: strings.TrimSpace(alta.Apellido2)})
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == "23505" {
		return consultas.Obligado{}, fmt.Errorf("%s en %s: %w", alta.NIF, alta.Territorio, ErrObligadoExiste)
	}
	if err != nil {
		return consultas.Obligado{}, err
	}
	if _, err := s.CompletarMinimo(ctx, obligado.ID); err != nil {
		return consultas.Obligado{}, fmt.Errorf("árbol mínimo de %s: %w", alta.NIF, err)
	}
	return obligado, nil
}

// CompletarMinimo registra los ficheros mínimos del árbol que el obligado aún no tenga, uno a uno y sin sincronizar
// ningún árbol: lo registrado no se sustituye ni se da de baja, y las decisiones ya proyectadas no se tocan. Devuelve
// cuántos ha añadido.
func (s *Servicio) CompletarMinimo(ctx context.Context, obligado uuid.UUID) (int, error) {
	registrados, err := s.registrados(ctx, obligado)
	if err != nil {
		return 0, err
	}
	temporal, err := os.MkdirTemp("", "kuestor-minimo-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(temporal)
	for ruta, contenido := range arbol.Minimo() {
		if _, ok := registrados[ruta]; ok {
			continue
		}
		destino := filepath.Join(temporal, filepath.FromSlash(ruta))
		if err := os.MkdirAll(filepath.Dir(destino), 0o700); err != nil {
			return 0, err
		}
		if err := os.WriteFile(destino, []byte(contenido), 0o600); err != nil {
			return 0, err
		}
	}
	entradas, err := Recorrer(temporal)
	if err != nil {
		return 0, err
	}
	for _, entrada := range entradas {
		if err := s.subir(ctx, obligado, temporal, entrada); err != nil {
			return 0, fmt.Errorf("%s: %w", entrada.Ruta, err)
		}
	}
	return len(entradas), nil
}
