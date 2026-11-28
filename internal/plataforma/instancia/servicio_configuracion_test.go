package instancia

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Zetesis-Labs/kuestor/internal/configuracionfiscal"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd"
	"github.com/Zetesis-Labs/kuestor/internal/plataforma/bd/consultas"
	"github.com/google/uuid"
)

type almacenFallaOriginalConfiguracion struct {
	almacenEnMemoria
	fallarClave string
}

func (a *almacenFallaOriginalConfiguracion) Guardar(ctx context.Context, clave string, lector io.Reader, longitud int64, tipo string) error {
	if clave == a.fallarClave {
		return errors.New("objeto original temporalmente indisponible")
	}
	return a.almacenEnMemoria.Guardar(ctx, clave, lector, longitud, tipo)
}

func TestPunteroConfiguracionSePublicaDespuesDeSusOriginales(t *testing.T) {
	url := os.Getenv("KUESTOR_TEST_BD_URL")
	if url == "" {
		t.Skip("KUESTOR_TEST_BD_URL no definida")
	}
	ctx := context.Background()
	base, err := bd.Abrir(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	for _, previo := range []bool{false, true} {
		t.Run(map[bool]string{false: "normal", true: "arranque"}[previo], func(t *testing.T) {
			obligado, err := base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "T" + uuid.NewString()[:8], Nombre: "Prueba"})
			if err != nil {
				t.Fatal(err)
			}
			almacen := &almacenFallaOriginalConfiguracion{almacenEnMemoria: almacenEnMemoria{}}
			s := &Servicio{BD: base, Objetos: almacen}
			raiz := t.TempDir()
			primera := guardarVersionConfiguracion(t, raiz, `{"version":1}`, "2026-10-25T10:00:00Z")
			inicial, err := s.Sincronizar(ctx, obligado.ID, raiz)
			if err != nil {
				t.Fatal(err)
			}
			segunda := guardarVersionConfiguracion(t, raiz, `{"version":2}`, "2026-10-25T11:00:00Z")
			almacen.fallarClave = ClaveObjeto(obligado.ID.String(), huellaConfiguracion(t, raiz, segunda.Ruta))
			var fallo error
			if previo {
				futuro := time.Now().Add(time.Hour)
				puntero := filepath.Join(raiz, filepath.FromSlash(configuracionfiscal.Ruta))
				if err := os.Chtimes(puntero, futuro, futuro); err != nil {
					t.Fatal(err)
				}
				_, fallo = s.SincronizarPrevio(ctx, obligado.ID, raiz)
			} else {
				_, fallo = s.SincronizarConocidos(ctx, obligado.ID, raiz, inicial.Conocidos)
			}
			if fallo == nil {
				t.Fatal("aceptó fallo al guardar el original de la versión")
			}
			materializada := t.TempDir()
			if _, err := s.Materializar(ctx, obligado.ID, materializada); err != nil {
				t.Fatal(err)
			}
			vigente, err := configuracionfiscal.Leer(materializada)
			if err != nil || vigente.ID != primera.ID {
				t.Fatalf("puntero avanzó sin original: %s, esperado %s: %v", vigente.ID, primera.ID, err)
			}
			almacen.fallarClave = ""
			if previo {
				_, err = s.SincronizarPrevio(ctx, obligado.ID, raiz)
			} else {
				_, err = s.SincronizarConocidos(ctx, obligado.ID, raiz, inicial.Conocidos)
			}
			if err != nil {
				t.Fatalf("reintento de publicación: %v", err)
			}
			recuperada := t.TempDir()
			if _, err := s.Materializar(ctx, obligado.ID, recuperada); err != nil {
				t.Fatal(err)
			}
			vigente, err = configuracionfiscal.Leer(recuperada)
			if err != nil || vigente.ID != segunda.ID {
				t.Fatalf("reintento no publicó original y puntero: %s, esperado %s: %v", vigente.ID, segunda.ID, err)
			}
		})
	}
}

func TestPunteroConfiguracionNoPublicaCadenaAlterada(t *testing.T) {
	url := os.Getenv("KUESTOR_TEST_BD_URL")
	if url == "" {
		t.Skip("KUESTOR_TEST_BD_URL no definida")
	}
	ctx := context.Background()
	base, err := bd.Abrir(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer base.Cerrar()
	if err := base.Migrar(ctx); err != nil {
		t.Fatal(err)
	}
	obligado, err := base.Consultas.CrearObligado(ctx, consultas.CrearObligadoParams{ID: bd.NuevoID(), Territorio: "bizkaia", Nif: "T" + uuid.NewString()[:8], Nombre: "Prueba"})
	if err != nil {
		t.Fatal(err)
	}
	s := &Servicio{BD: base, Objetos: almacenEnMemoria{}}
	raiz := t.TempDir()
	primera := guardarVersionConfiguracion(t, raiz, `{"version":1}`, "2026-10-25T10:00:00Z")
	inicial, err := s.Sincronizar(ctx, obligado.ID, raiz)
	if err != nil {
		t.Fatal(err)
	}
	segunda := guardarVersionConfiguracion(t, raiz, `{"version":2}`, "2026-10-25T11:00:00Z")
	if err := os.WriteFile(filepath.Join(raiz, filepath.FromSlash(segunda.Ruta)), []byte(`{"alterado":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SincronizarConocidos(ctx, obligado.ID, raiz, inicial.Conocidos); err == nil {
		t.Fatal("publicó una cadena con original alterado")
	}
	materializada := t.TempDir()
	if _, err := s.Materializar(ctx, obligado.ID, materializada); err != nil {
		t.Fatal(err)
	}
	vigente, err := configuracionfiscal.Leer(materializada)
	if err != nil || vigente.ID != primera.ID {
		t.Fatalf("puntero avanzó hacia cadena alterada: %s: %v", vigente.ID, err)
	}
}

func guardarVersionConfiguracion(t *testing.T, raiz, perfil, momento string) configuracionfiscal.Estado {
	t.Helper()
	actual, err := configuracionfiscal.Leer(raiz)
	if err != nil {
		t.Fatal(err)
	}
	datos := actual.Datos
	datos.Perfil = json.RawMessage(perfil)
	guardada, err := configuracionfiscal.Guardar(raiz, actual.Huella, datos, momento, "titular", "Prueba de publicación")
	if err != nil {
		t.Fatal(err)
	}
	return guardada
}

func huellaConfiguracion(t *testing.T, raiz, ruta string) string {
	t.Helper()
	entradas, err := Recorrer(raiz)
	if err != nil {
		t.Fatal(err)
	}
	for _, entrada := range entradas {
		if entrada.Ruta == ruta {
			return entrada.SHA256
		}
	}
	t.Fatalf("no existe %s", ruta)
	return ""
}
