package instancia

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
)

// Subir incorpora un fichero local a la instancia en la ruta relativa indicada, sin pasar por el árbol de trabajo.
// La ruta debe pertenecer a una carpeta de la instancia (originales/, asistencia/…).
func (s *Servicio) Subir(ctx context.Context, obligado uuid.UUID, local, destino string) (Entrada, error) {
	destino = strings.TrimPrefix(filepath.ToSlash(filepath.Clean("/"+destino)), "/")
	clase, ok := ClaseDe(destino)
	if !ok {
		return Entrada{}, fmt.Errorf("%s no está en una carpeta de la instancia (originales, facturas-compra, facturas-venta, extracciones, inventarios, asistencia, datos, analisis)", destino)
	}
	sum, size, err := huella(local)
	if err != nil {
		return Entrada{}, err
	}
	entry := Entrada{Ruta: destino, SHA256: sum, Bytes: size, Clase: clase}
	key := ClaveObjeto(obligado.String(), sum)
	exists, err := s.Objetos.Existe(ctx, key)
	if err != nil {
		return entry, err
	}
	if !exists {
		file, err := os.Open(local)
		if err != nil {
			return entry, err
		}
		err = s.Objetos.Guardar(ctx, key, file, size, TipoDe(destino))
		file.Close()
		if err != nil {
			return entry, err
		}
	}
	_, err = s.BD.Consultas.GuardarFichero(ctx, consultas.GuardarFicheroParams{ID: bd.NuevoID(), ObligadoID: obligado, Ruta: destino,
		Clase: clase, Sha256: sum, Bytes: size, Tipo: TipoDe(destino), ClaveObjeto: key})
	if errors.Is(err, pgx.ErrNoRows) {
		return entry, fmt.Errorf("%s tiene otro contenido que el registrado: %w", destino, ErrOriginal)
	}
	return entry, err
}

// Version identifica el estado del árbol registrado: cambia cuando se añade, sustituye o da de baja un fichero.
func (s *Servicio) Version(ctx context.Context, obligado uuid.UUID) (string, error) {
	row, err := s.BD.Consultas.VersionDeArbol(ctx, obligado)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d@%s", row.Ficheros, row.Ultimo.Time.UTC().Format("2006-01-02T15:04:05.000000")), nil
}
