package modelo390

import (
	"fmt"
	"strconv"
	"strings"
)

func decimalPresentacion(c Centimos) string {
	s := strconv.FormatInt(int64(c), 10)
	signo := ""
	if strings.HasPrefix(s, "-") {
		signo = "-"
		s = s[1:]
	}
	for len(s) < 3 {
		s = "0" + s
	}
	return signo + s[:len(s)-2] + "." + s[len(s)-2:]
}
func detallePresentacion(d Declaracion) map[string]string {
	datos := map[string]string{}
	for _, grupo := range []struct {
		prefijo string
		rangos  []RangoFacturas
	}{{"EMI", d.Facturas.Emitidas}, {"REC", d.Facturas.Recibidas}} {
		var host strings.Builder
		for i := 0; i < 5; i++ {
			r := RangoFacturas{}
			if i < len(grupo.rangos) {
				r = grupo.rangos[i]
			}
			sufijo := fmt.Sprintf("_%02d", i+1)
			datos["FACTURAS."+grupo.prefijo+"_SERIE"+sufijo] = strings.ToUpper(r.Serie)
			if r.Inicio != 0 {
				datos["FACTURAS."+grupo.prefijo+"_INICIO"+sufijo] = strconv.FormatInt(int64(r.Inicio), 10)
			}
			if r.Fin != 0 {
				datos["FACTURAS."+grupo.prefijo+"_FIN"+sufijo] = strconv.FormatInt(int64(r.Fin), 10)
			}
			fmt.Fprintf(&host, "%-8s", strings.ToUpper(strings.TrimSpace(r.Serie)))
			if r.Inicio != 0 {
				fmt.Fprintf(&host, "%09d", r.Inicio)
			}
			if r.Fin != 0 {
				fmt.Fprintf(&host, "%09d", r.Fin)
			}
		}
		if len(grupo.rangos) > 0 && grupo.rangos[0].Fin != 0 {
			datos["Otros.PDF_FACTURAS_"+grupo.prefijo] = host.String()
		}
	}
	for i, r := range d.Prorratas {
		sufijo := fmt.Sprintf("_%02d", i+1)
		for k, v := range map[string]string{"PR_CNAE": r.CNAE, "PR_OBS": strings.ToUpper(r.Actividad), "PR_IM_OP": decimalPresentacion(r.Total), "PR_IM_DED": decimalPresentacion(r.ConDerecho), "PR_TIPO": r.Tipo, "PR_POR": strconv.Itoa(r.Porcentaje), "PDF_OP": strconv.FormatInt(int64(r.Total), 10), "PDF_DED": strconv.FormatInt(int64(r.ConDerecho), 10), "PDF_POR": fmt.Sprintf("%06d", r.Porcentaje*1000)} {
			datos["PRORRATA."+k+sufijo] = v
		}
	}
	return datos
}
