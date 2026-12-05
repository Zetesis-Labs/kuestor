package demo

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
)

// Cliente habla con el servidor del producto en proceso, como el panel: con la cookie de su sesión y la cabecera del panel.
type Cliente struct {
	handler http.Handler
	cookie  *http.Cookie
}

// Respuesta es lo que contesta el servidor a una petición.
type Respuesta struct {
	Estado int
	Cuerpo []byte
}

func (r Respuesta) String() string { return fmt.Sprintf("%d %s", r.Estado, bytes.TrimSpace(r.Cuerpo)) }

// Entrar abre sesión con un usuario y devuelve un cliente con su cookie.
func Entrar(handler http.Handler, correo, contrasena string) (*Cliente, error) {
	c := &Cliente{handler: handler}
	r, cookies, err := c.peticion(http.MethodPost, "/acceso/entrar", "application/json", jsonDe(map[string]string{"correo": correo, "contrasena": contrasena}))
	if err != nil {
		return nil, err
	}
	if r.Estado != http.StatusOK {
		return nil, fmt.Errorf("entrar como %s: %s", correo, r)
	}
	for _, cookie := range cookies {
		if cookie.Name == "kuestor_sesion" {
			c.cookie = cookie
		}
	}
	if c.cookie == nil {
		return nil, fmt.Errorf("entrar como %s: sin cookie de sesión", correo)
	}
	return c, nil
}

func jsonDe(v any) []byte {
	datos, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return datos
}

func (c *Cliente) peticion(metodo, ruta, tipo string, cuerpo []byte) (Respuesta, []*http.Cookie, error) {
	req := httptest.NewRequest(metodo, ruta, bytes.NewReader(cuerpo))
	req.Header.Set("X-Archivo-Panel", "1")
	if tipo != "" {
		req.Header.Set("Content-Type", tipo)
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	grabadora := httptest.NewRecorder()
	c.handler.ServeHTTP(grabadora, req)
	cuerpoRespuesta, err := io.ReadAll(grabadora.Result().Body)
	return Respuesta{Estado: grabadora.Code, Cuerpo: cuerpoRespuesta}, grabadora.Result().Cookies(), err
}

// Get lee una ruta.
func (c *Cliente) Get(ruta string) (Respuesta, error) {
	r, _, err := c.peticion(http.MethodGet, ruta, "", nil)
	return r, err
}

// PostJSON envía un cuerpo JSON.
func (c *Cliente) PostJSON(ruta string, cuerpo any) (Respuesta, error) {
	r, _, err := c.peticion(http.MethodPost, ruta, "application/json", jsonDe(cuerpo))
	return r, err
}

// Borrar envía un DELETE a una ruta.
func (c *Cliente) Borrar(ruta string) (Respuesta, error) {
	r, _, err := c.peticion(http.MethodDelete, ruta, "", nil)
	return r, err
}

// Subir envía un fichero como multipart con los campos dados.
func (c *Cliente) Subir(ruta, campoFichero, nombre string, contenido []byte, campos map[string]string) (Respuesta, error) {
	var cuerpo bytes.Buffer
	escritor := multipart.NewWriter(&cuerpo)
	for k, v := range campos {
		if err := escritor.WriteField(k, v); err != nil {
			return Respuesta{}, err
		}
	}
	parte, err := escritor.CreateFormFile(campoFichero, nombre)
	if err != nil {
		return Respuesta{}, err
	}
	if _, err = parte.Write(contenido); err != nil {
		return Respuesta{}, err
	}
	if err = escritor.Close(); err != nil {
		return Respuesta{}, err
	}
	r, _, err := c.peticion(http.MethodPost, ruta, escritor.FormDataContentType(), cuerpo.Bytes())
	return r, err
}

// Titular entra como el titular de la demostración.
func (e *Entorno) Titular() (*Cliente, error) { return Entrar(e.handler, CorreoTitular, Contrasena) }

// Lectura entra como el usuario de solo lectura.
func (e *Entorno) Lectura() (*Cliente, error) { return Entrar(e.handler, CorreoLectura, Contrasena) }
