// Package migracion carga una instancia que vive como árbol de ficheros (el archivo fiscal de referencia) en la
// base de datos y el almacén de objetos del producto, con su obligado, sus secretos y su primer usuario.
package migracion

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/Zetesis-Labs/kuestor/internal/archivos"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/acceso"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/instancia"
)

// Opciones de una migración.
type Opciones struct {
	Raiz              string
	Config            string
	Correo            string
	Nombre            string
	FicheroContrasena string
	Forzar            bool
	Territorio        string
	NIF               string
	NombreObligado    string
	Apellido1         string
	Apellido2         string
}

// Resultado resume lo migrado.
type Resultado struct {
	Obligado       uuid.UUID
	ObligadoNuevo  bool
	Usuario        uuid.UUID
	UsuarioNuevo   bool
	Secretos       []string
	Sincronizacion instancia.Resumen
	Completados    int
}

func (r Resultado) String() string {
	estado := func(nuevo bool) string {
		if nuevo {
			return "creado"
		}
		return "ya existía"
	}
	return fmt.Sprintf("Obligado %s (%s). Usuario %s (%s). Secretos: %s. Árbol: %s. Ficheros mínimos añadidos: %d.", r.Obligado, estado(r.ObligadoNuevo),
		r.Usuario, estado(r.UsuarioNuevo), strings.Join(r.Secretos, ", "), r.Sincronizacion, r.Completados)
}

type titular struct {
	Obligado struct {
		NIF       string `json:"nif"`
		Nombre    string `json:"nombre"`
		Apellido1 string `json:"apellido1"`
		Apellido2 string `json:"apellido2"`
	} `json:"obligado"`
}

// Migrar crea o localiza el obligado, sube el árbol, guarda los secretos de la carpeta de configuración y deja un
// usuario titular; si el usuario se crea, su contraseña inicial se escribe en FicheroContrasena con permisos 0600 y
// nunca se imprime.
func Migrar(ctx context.Context, inst *instancia.Servicio, acc *acceso.Servicio, o Opciones) (Resultado, error) {
	var result Resultado
	if o.Territorio == "" {
		o.Territorio = "bizkaia"
	}
	if err := completarObligado(&o); err != nil {
		return result, err
	}
	q := inst.BD.Consultas
	obligado, err := q.ObligadoPorNIF(ctx, consultas.ObligadoPorNIFParams{Territorio: o.Territorio, Nif: o.NIF})
	if errors.Is(err, pgx.ErrNoRows) {
		obligado, err = q.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: o.Territorio, Nif: o.NIF,
			Nombre: o.NombreObligado, Apellido1: o.Apellido1, Apellido2: o.Apellido2})
		result.ObligadoNuevo = true
	}
	if err != nil {
		return result, err
	}
	result.Obligado = obligado.ID
	if !result.ObligadoNuevo && !o.Forzar {
		existing, err := q.FicherosDeObligado(ctx, obligado.ID)
		if err != nil {
			return result, err
		}
		if len(existing) > 0 {
			return result, fmt.Errorf("el obligado %s ya tiene %d ficheros cargados; volver a migrar sobrescribiría lo que el producto haya cambiado desde entonces (usa -forzar si es lo que quieres)", o.NIF, len(existing))
		}
	}

	if o.Config != "" {
		for clase, name := range map[string]string{instancia.SecretoHolded: "holded-api-key", instancia.SecretoCertificado: "lroe/certificado.p12",
			instancia.SecretoTitular: "lroe/titular.json"} {
			data, err := os.ReadFile(filepath.Join(o.Config, name))
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return result, err
			}
			if err := inst.GuardarSecreto(ctx, obligado.ID, clase, data); err != nil {
				return result, err
			}
			result.Secretos = append(result.Secretos, clase)
		}
	}
	if len(result.Secretos) == 0 {
		result.Secretos = []string{"ninguno"}
	}

	if o.Correo != "" {
		user, err := q.UsuarioPorCorreo(ctx, strings.ToLower(strings.TrimSpace(o.Correo)))
		if errors.Is(err, pgx.ErrNoRows) {
			password, err := acceso.ContrasenaAleatoria()
			if err != nil {
				return result, err
			}
			if o.FicheroContrasena == "" {
				return result, fmt.Errorf("el usuario %s no existe: indica -fichero-contrasena para dejar su contraseña inicial", o.Correo)
			}
			if err := os.MkdirAll(filepath.Dir(o.FicheroContrasena), 0o700); err != nil {
				return result, err
			}
			if err := os.WriteFile(o.FicheroContrasena, []byte(password+"\n"), 0o600); err != nil {
				return result, err
			}
			user, err = acc.CrearUsuario(ctx, o.Correo, o.Nombre, password)
			if err != nil {
				return result, err
			}
			result.UsuarioNuevo = true
		} else if err != nil {
			return result, err
		}
		result.Usuario = user.ID
		if _, err := q.CrearPertenencia(ctx, consultas.CrearPertenenciaParams{UsuarioID: user.ID, ObligadoID: obligado.ID, Rol: "titular"}); err != nil {
			return result, err
		}
	}

	result.Sincronizacion, err = inst.Sincronizar(ctx, obligado.ID, o.Raiz)
	if err != nil {
		return result, fmt.Errorf("sincronizar %s: %w", o.Raiz, err)
	}
	if result.Completados, err = inst.CompletarMinimo(ctx, obligado.ID); err != nil {
		return result, fmt.Errorf("completar el árbol mínimo: %w", err)
	}

	return result, nil
}

func completarObligado(o *Opciones) error {
	if o.NIF == "" && o.Config != "" {
		var holder titular
		if err := archivos.ReadJSON(filepath.Join(o.Config, "lroe", "titular.json"), &holder); err == nil {
			o.NIF, o.NombreObligado, o.Apellido1, o.Apellido2 = holder.Obligado.NIF, holder.Obligado.Nombre, holder.Obligado.Apellido1, holder.Obligado.Apellido2
		}
	}
	if o.NIF == "" || o.NombreObligado == "" {
		return fmt.Errorf("faltan el NIF y el nombre del obligado: indícalos con -nif y -nombre-obligado o deja lroe/titular.json en la carpeta de configuración")
	}
	return nil
}
