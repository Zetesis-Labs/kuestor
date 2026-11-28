// Paquete objetos guarda y lee objetos en S3 o en una carpeta local.
//
// Funciona contra RustFS o MinIO en desarrollo (endpoint propio y direccionamiento
// por ruta) y contra cualquier S3 en producción (endpoint vacío).
//
// Los checksums adicionales del SDK (CRC32 por defecto en las subidas y
// validación en las descargas) se activan solo cuando el servicio los exige:
// RustFS y MinIO antiguos no soportan los trailers de integridad que el SDK
// añade por defecto desde 2025, y con ellos fallan las subidas en streaming.
// Las subidas usan el gestor de transferencias, que acepta lectores sin Seek
// (ficheros grandes, tuberías) y parte en multipart cuando hace falta.
package objetos

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
)

// Opciones configura la conexión con el almacén de objetos.
type Opciones struct {
	Endpoint   string
	Region     string
	Cubo       string
	Clave      string
	Secreto    string
	EstiloRuta bool
}

// Almacen guarda y lee objetos, comprueba su disponibilidad y prepara su espacio.
type Almacen interface {
	Cubo() string
	AsegurarCubo(context.Context) error
	Comprobar(context.Context) error
	Guardar(context.Context, string, io.Reader, int64, string) error
	Abrir(context.Context, string) (io.ReadCloser, error)
	Existe(context.Context, string) (bool, error)
}

type almacenS3 struct {
	cliente *s3.Client
	subidas *transfermanager.Client
	cubo    string
}

// Abrir crea un almacén con credenciales estáticas; no hace ninguna petición.
func Abrir(ctx context.Context, opciones Opciones) (Almacen, error) {
	if opciones.Cubo == "" {
		return nil, errors.New("objetos: el cubo es obligatorio")
	}
	region := opciones.Region
	if region == "" {
		region = "us-east-1"
	}
	cliente := s3.New(s3.Options{
		Region:                     region,
		Credentials:                credentials.NewStaticCredentialsProvider(opciones.Clave, opciones.Secreto, ""),
		UsePathStyle:               opciones.EstiloRuta,
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	}, func(o *s3.Options) {
		if opciones.Endpoint != "" {
			o.BaseEndpoint = aws.String(opciones.Endpoint)
		}
	})
	return &almacenS3{
		cliente: cliente,
		subidas: transfermanager.New(cliente),
		cubo:    opciones.Cubo,
	}, nil
}

// Cubo devuelve el nombre del cubo.
func (a *almacenS3) Cubo() string { return a.cubo }

// AsegurarCubo crea el cubo si no existe; tolera que ya exista.
func (a *almacenS3) AsegurarCubo(ctx context.Context) error {
	_, err := a.cliente.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(a.cubo)})
	if err == nil {
		return nil
	}
	if !esNoEncontrado(err) {
		return fmt.Errorf("objetos: comprobar cubo %q: %w", a.cubo, err)
	}
	_, err = a.cliente.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String(a.cubo)})
	if err != nil {
		var propio *types.BucketAlreadyOwnedByYou
		var existe *types.BucketAlreadyExists
		if errors.As(err, &propio) || errors.As(err, &existe) {
			return nil
		}
		return fmt.Errorf("objetos: crear cubo %q: %w", a.cubo, err)
	}
	return nil
}

// Comprobar dice si el almacén responde y el cubo existe; sirve a la sonda de salud.
func (a *almacenS3) Comprobar(ctx context.Context) error {
	if _, err := a.cliente.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(a.cubo)}); err != nil {
		return fmt.Errorf("objetos: cubo %q: %w", a.cubo, err)
	}
	return nil
}

// Guardar sube r bajo clave; bytes es la longitud total y puede ser -1 si se desconoce.
func (a *almacenS3) Guardar(ctx context.Context, clave string, r io.Reader, bytes int64, tipo string) error {
	entrada := &transfermanager.UploadObjectInput{
		Bucket: aws.String(a.cubo),
		Key:    aws.String(clave),
		Body:   r,
	}
	if bytes >= 0 {
		entrada.ContentLength = aws.Int64(bytes)
	}
	if tipo != "" {
		entrada.ContentType = aws.String(tipo)
	}
	if _, err := a.subidas.UploadObject(ctx, entrada); err != nil {
		return fmt.Errorf("objetos: guardar %q: %w", clave, err)
	}
	return nil
}

// Abrir devuelve el contenido de clave; el llamante debe cerrarlo.
func (a *almacenS3) Abrir(ctx context.Context, clave string) (io.ReadCloser, error) {
	salida, err := a.cliente.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(a.cubo),
		Key:    aws.String(clave),
	})
	if err != nil {
		var noClave *types.NoSuchKey
		if errors.As(err, &noClave) || esNoEncontrado(err) {
			return nil, fmt.Errorf("objetos: no existe %q en el cubo %q", clave, a.cubo)
		}
		return nil, fmt.Errorf("objetos: abrir %q: %w", clave, err)
	}
	return salida.Body, nil
}

// Existe indica si clave existe en el cubo.
func (a *almacenS3) Existe(ctx context.Context, clave string) (bool, error) {
	_, err := a.cliente.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(a.cubo),
		Key:    aws.String(clave),
	})
	if err == nil {
		return true, nil
	}
	if esNoEncontrado(err) {
		return false, nil
	}
	return false, fmt.Errorf("objetos: comprobar %q: %w", clave, err)
}

func esNoEncontrado(err error) bool {
	var noHay *types.NotFound
	var noClave *types.NoSuchKey
	var noCubo *types.NoSuchBucket
	if errors.As(err, &noHay) || errors.As(err, &noClave) || errors.As(err, &noCubo) {
		return true
	}
	var api smithy.APIError
	if errors.As(err, &api) {
		switch api.ErrorCode() {
		case "NotFound", "NoSuchKey", "NoSuchBucket":
			return true
		}
	}
	return false
}
