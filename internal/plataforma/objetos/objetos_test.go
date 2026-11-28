package objetos

import (
	"bytes"
	"context"
	"io"
	"os"
	"testing"
	"time"
)

func TestIntegracion(t *testing.T) {
	endpoint := os.Getenv("KUESTOR_TEST_S3_ENDPOINT")
	if endpoint == "" {
		t.Skip("KUESTOR_TEST_S3_ENDPOINT no definida")
	}
	ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancelar()

	a, err := Abrir(ctx, Opciones{
		Endpoint:   endpoint,
		Region:     "us-east-1",
		Cubo:       "prueba-objetos",
		Clave:      os.Getenv("KUESTOR_TEST_S3_CLAVE"),
		Secreto:    os.Getenv("KUESTOR_TEST_S3_SECRETO"),
		EstiloRuta: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if a.Cubo() != "prueba-objetos" {
		t.Fatalf("cubo inesperado %q", a.Cubo())
	}
	for i := 0; i < 2; i++ {
		if err := a.AsegurarCubo(ctx); err != nil {
			t.Fatalf("AsegurarCubo %d: %v", i, err)
		}
	}

	texto := []byte("hola, objetos")
	if err := a.Guardar(ctx, "texto/hola.txt", bytes.NewReader(texto), int64(len(texto)), "text/plain"); err != nil {
		t.Fatal(err)
	}
	if ok, err := a.Existe(ctx, "texto/hola.txt"); err != nil || !ok {
		t.Fatalf("Existe = %v, %v", ok, err)
	}
	r, err := a.Abrir(ctx, "texto/hola.txt")
	if err != nil {
		t.Fatal(err)
	}
	leido, err := io.ReadAll(r)
	r.Close()
	if err != nil || !bytes.Equal(leido, texto) {
		t.Fatalf("contenido %q, %v", leido, err)
	}
	if ok, err := a.Existe(ctx, "texto/otra.txt"); err != nil || ok {
		t.Fatalf("Existe otra = %v, %v", ok, err)
	}
	if r, err := a.Abrir(ctx, "texto/otra.txt"); err == nil {
		r.Close()
		t.Fatal("Abrir de clave inexistente debería fallar")
	}

	const tamano = 50 << 20
	f, err := os.CreateTemp(t.TempDir(), "grande-*")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	bloque := bytes.Repeat([]byte("0123456789abcdef"), 1<<16)
	for escrito := 0; escrito < tamano; escrito += len(bloque) {
		if _, err := f.Write(bloque); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if err := a.Guardar(ctx, "grande/50mb.bin", f, tamano, "application/octet-stream"); err != nil {
		t.Fatal(err)
	}
	g, err := a.Abrir(ctx, "grande/50mb.bin")
	if err != nil {
		t.Fatal(err)
	}
	n, err := io.Copy(io.Discard, g)
	g.Close()
	if err != nil || n != tamano {
		t.Fatalf("descargados %d bytes, %v", n, err)
	}

	tuberia, escritor := io.Pipe()
	go func() {
		escritor.Write(texto)
		escritor.Close()
	}()
	if err := a.Guardar(ctx, "texto/tuberia.txt", tuberia, -1, "text/plain"); err != nil {
		t.Fatalf("lector sin tamaño: %v", err)
	}
}
