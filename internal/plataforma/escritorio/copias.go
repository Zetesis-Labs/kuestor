package escritorio

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/zalando/go-keyring"
)

const (
	servicioCopias = "Kuestor · copias"
	ficheroCopias  = "copias.json"
)

// Copias es la copia automática que la ventana hace al cerrar: la carpeta donde se guardan, la entrada del llavero
// con su contraseña y cómo fue la última.
type Copias struct {
	Carpeta string `json:"carpeta"`
	Llavero string `json:"llavero"`
	Ultima  string `json:"ultima,omitempty"`
	Fallo   string `json:"fallo,omitempty"`
	FalloEl string `json:"fallo_el,omitempty"`
	Aviso   string `json:"aviso,omitempty"`
	AvisoEl string `json:"aviso_el,omitempty"`
}

// LeerCopias devuelve la configuración de la copia automática, o false si no está activada.
func LeerCopias(ruta string) (Copias, bool, error) {
	datos, err := os.ReadFile(filepath.Join(ruta, ficheroCopias))
	if errors.Is(err, os.ErrNotExist) {
		return Copias{}, false, nil
	}
	if err != nil {
		return Copias{}, false, err
	}
	var copias Copias
	if err := json.Unmarshal(datos, &copias); err != nil || copias.Carpeta == "" || copias.Llavero == "" {
		return Copias{}, false, fmt.Errorf("la configuración de la copia automática (%s) está dañada: vuelve a configurarla", ficheroCopias)
	}
	return copias, true, nil
}

// GuardarCopias deja la configuración de la copia automática en la carpeta de datos.
func GuardarCopias(ruta string, copias Copias) error {
	datos, err := json.MarshalIndent(copias, "", "  ")
	if err != nil {
		return err
	}
	return guardarPrivado(filepath.Join(ruta, ficheroCopias), append(datos, '\n'))
}

// ConfigurarCopias activa la copia automática en carpeta con la contraseña dada, que se guarda en el llavero del
// sistema. Sustituye la configuración anterior, si la había, y borra su contraseña.
func ConfigurarCopias(ruta, carpeta, contrasena string) (Copias, error) {
	if !filepath.IsAbs(carpeta) {
		return Copias{}, errors.New("la carpeta de las copias tiene que ser una ruta absoluta")
	}
	if info, err := os.Stat(carpeta); err != nil || !info.IsDir() {
		return Copias{}, fmt.Errorf("la carpeta de las copias no está disponible: %s", carpeta)
	}
	if dentro, _ := filepath.Rel(ruta, carpeta); dentro == "." || (!strings.HasPrefix(dentro, "..") && !filepath.IsAbs(dentro)) {
		return Copias{}, errors.New("las copias no pueden ir dentro de la carpeta de datos de Kuestor: elige otra, mejor en otro disco")
	}
	prueba, err := os.CreateTemp(carpeta, ".prueba-kuestor-")
	if err != nil {
		return Copias{}, fmt.Errorf("no se puede escribir en la carpeta de las copias: %w", err)
	}
	if err := errors.Join(prueba.Close(), os.Remove(prueba.Name())); err != nil {
		return Copias{}, fmt.Errorf("en la carpeta de las copias se puede escribir pero no borrar, y las copias antiguas no se podrían quitar: %w", err)
	}
	anterior, habia, errAnterior := LeerCopias(ruta)
	id := uuid.NewString()
	if err := keyring.Set(servicioCopias, id, contrasena); err != nil {
		return Copias{}, fmt.Errorf("guardar la contraseña de las copias en el llavero: %w", err)
	}
	if guardada, err := keyring.Get(servicioCopias, id); err != nil || guardada != contrasena {
		return Copias{}, errors.Join(errors.New("el llavero no devolvió la contraseña de las copias que se acaba de guardar"), borrarDelLlavero(id))
	}
	copias := Copias{Carpeta: carpeta, Llavero: id}
	if err := GuardarCopias(ruta, copias); err != nil {
		return Copias{}, errors.Join(err, borrarDelLlavero(id))
	}
	if errAnterior != nil {
		return copias, fmt.Errorf("la copia automática quedó configurada, pero la configuración anterior estaba dañada y su contraseña puede seguir en el llavero, en la entrada «%s»", servicioCopias)
	}
	if habia && anterior.Llavero != id {
		if err := borrarDelLlavero(anterior.Llavero); err != nil {
			return copias, fmt.Errorf("la copia automática quedó configurada, pero no se pudo quitar la contraseña anterior: %w", err)
		}
	}
	return copias, nil
}

// DesactivarCopias quita la copia automática y su contraseña del llavero; las copias ya hechas se quedan donde están.
func DesactivarCopias(ruta string) error {
	copias, habia, errLeer := LeerCopias(ruta)
	if errLeer == nil && habia {
		if err := borrarDelLlavero(copias.Llavero); err != nil {
			return err
		}
	}
	if err := os.Remove(filepath.Join(ruta, ficheroCopias)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if errLeer != nil {
		return fmt.Errorf("la copia automática quedó desactivada, pero su configuración estaba dañada y su contraseña puede seguir en el llavero, en la entrada «%s»", servicioCopias)
	}
	return nil
}

// AnotarFallo deja en la configuración de la copia automática por qué no se hizo, para que la ventana lo enseñe.
func AnotarFallo(ruta, motivo string, cuando time.Time) error {
	copias, activa, err := LeerCopias(ruta)
	if err != nil || !activa {
		return err
	}
	copias.Fallo, copias.FalloEl = motivo, cuando.Format(time.RFC3339)
	return GuardarCopias(ruta, copias)
}

func borrarDelLlavero(id string) error {
	if err := keyring.Delete(servicioCopias, id); err != nil && !errors.Is(err, keyring.ErrNotFound) {
		return fmt.Errorf("borrar la contraseña de las copias del llavero (entrada «%s»): %w", servicioCopias, err)
	}
	return nil
}

// ContrasenaDeCopias lee del llavero la contraseña de la copia automática.
func ContrasenaDeCopias(copias Copias) (string, error) {
	contrasena, err := keyring.Get(servicioCopias, copias.Llavero)
	if err != nil {
		return "", fmt.Errorf("leer la contraseña de las copias del llavero (vuelve a configurar la copia automática): %w", err)
	}
	return contrasena, nil
}

// Apartar mueve la carpeta de datos a otra hermana con el momento en el nombre y devuelve dónde quedó. No borra nada:
// así se restaura una copia sin perder la instalación que había. Si la carpeta no existe o está vacía, no mueve nada
// y devuelve "".
func Apartar(ruta string, ahora time.Time) (string, error) {
	entradas, err := os.ReadDir(ruta)
	if errors.Is(err, os.ErrNotExist) || (err == nil && len(entradas) == 0) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	reserva, err := Reservar(ruta)
	if err != nil {
		return "", err
	}
	if err := reserva.Close(); err != nil {
		return "", err
	}
	destino := ruta + ".anterior-" + ahora.Format("20060102-150405")
	if _, err := os.Stat(destino); !errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("ya existe %s: espera un segundo y vuelve a intentarlo", destino)
	}
	if err := os.Rename(ruta, destino); err != nil {
		return "", fmt.Errorf("apartar la instalación actual: %w", err)
	}
	return destino, nil
}

// Desechar borra una instalación que se quedó a medio crear y las claves que dejó en el llavero.
func Desechar(ruta string) error {
	var fallos []error
	for referencia, servicio := range map[string]string{"secretos.id": servicioSecretos, "llavero.id": servicioLlavero} {
		id, err := os.ReadFile(filepath.Join(ruta, referencia))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			fallos = append(fallos, err)
			continue
		}
		if err := keyring.Delete(servicio, strings.TrimSpace(string(id))); err != nil && !errors.Is(err, keyring.ErrNotFound) {
			fallos = append(fallos, fmt.Errorf("borrar la clave %s del llavero: %w", referencia, err))
		}
	}
	if err := os.RemoveAll(ruta); err != nil {
		fallos = append(fallos, err)
	}
	return errors.Join(fallos...)
}

// Devolver deja la instalación apartada donde estaba; la carpeta de datos tiene que haberse desechado antes.
func Devolver(apartada, ruta string) error {
	if err := os.Rename(apartada, ruta); err != nil {
		return fmt.Errorf("devolver la instalación anterior desde %s: %w", apartada, err)
	}
	return nil
}
