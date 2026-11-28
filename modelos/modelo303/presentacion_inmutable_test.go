package modelo303

import "testing"

func TestPresentacionConservaDeclaracionIndependiente(t *testing.T) {
	d := Declaracion{Ejercicio: 2026, Periodo: "1T", Declarante: Declarante{NIF: "00000000T", Nombre: "PRUEBA GOMEZ ANA"}, SinActividad: true, Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{}, Marcas: map[string]bool{}, Textos: map[string]string{}}
	c := ContextoDocumento{FechaGeneracion: "26/10/2026", HoraGeneracion: "02:00:08", SelloElectronico: "BFA HC399C25S"}
	r, err := GenerarPresentacion(d, "ensayo.zip", "C", c)
	if err != nil {
		t.Fatal(err)
	}
	d.Casillas["23"] = Importe{Centimos: 123, Presente: true}
	d.Porcentajes["32"] = 70000
	d.Marcas["1"] = true
	d.Textos["121"] = "MODIFICADO"
	if len(r.Declaracion.Casillas) != 0 || len(r.Declaracion.Porcentajes) != 0 || len(r.Declaracion.Marcas) != 0 || len(r.Declaracion.Textos) != 0 {
		t.Fatal("modificar entrada altera la declaración del ZIP ya generado")
	}
}
