package modelo390

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestEvaluarFiscal390CoincideConValidacionesJava(t *testing.T) {
	f, err := os.Open(filepath.Join("..", "..", "scripts", "bila", "testdata", "validaciones390-java.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	filas, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	type esperado struct{ errores, avisos []string }
	esperados := map[string]esperado{}
	for _, fila := range filas[1:] {
		if fila[1] == "perfil" {
			continue
		}
		e := esperados[fila[0]]
		switch fila[2] {
		case "error":
			e.errores = append(e.errores, fila[3])
		case "aviso":
			e.avisos = append(e.avisos, fila[3])
		}
		esperados[fila[0]] = e
	}
	base := func() Declaracion {
		return Declaracion{Ejercicio: 2025, Periodo: "0", Declarante: Declarante{NIF: "00000000T"}, Casillas: map[string]Importe{}, Porcentajes: map[string]Milesimas{"88": 100000}, Marcas: map[string]bool{}}
	}
	casos := map[string]struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{}
	casoProrratas := func(nombre string, general, especial bool, tipos ...string) {
		d := base()
		d.ProrrataGeneral = general
		d.ProrrataEspecial = especial
		for _, tipo := range tipos {
			d.Prorratas = append(d.Prorratas, Prorrata{Tipo: tipo})
		}
		casos[nombre] = struct {
			declaracion Declaracion
			contexto    ContextoValidacionFiscal
		}{declaracion: d}
	}
	casoProrratas("prorratas_general_sin_filas", true, false)
	casoProrratas("prorratas_especial_sin_filas", false, true)
	casoProrratas("prorratas_general_fila_g", true, false, "G")
	casoProrratas("prorratas_general_fila_e", true, false, "E")
	casoProrratas("prorratas_especial_fila_g", false, true, "G")
	casoProrratas("prorratas_especial_fila_e", false, true, "E")
	casoProrratas("prorratas_sin_marca_fila_g", false, false, "G")
	casoProrratas("prorratas_ambas_filas", true, true, "G", "E")
	casoInfo := func(nombre string, valores map[string]Centimos) {
		d := base()
		for codigo, valor := range valores {
			d.Casillas[codigo] = Importe{Centimos: valor, Presente: true}
		}
		casos[nombre] = struct {
			declaracion Declaracion
			contexto    ContextoValidacionFiscal
		}{declaracion: d}
	}
	casoInfo("info_base_sin_cuota", map[string]Centimos{"142": 10000})
	casoInfo("info_cuota_sin_base", map[string]Centimos{"143": 400})
	casoInfo("info_signo_opuesto", map[string]Centimos{"142": 10000, "143": -400})
	casoInfo("info_deduccion_excede_soportada", map[string]Centimos{"142": 10000, "143": 400, "144": 500})
	casoInfo("info_deduccion_negativa_excede", map[string]Centimos{"142": -10000, "143": -400, "144": -500})
	casoInfo("info_limite_bc", map[string]Centimos{"142": 1000000000000000})
	casoInfo("info_base_sin_cuota_gs", map[string]Centimos{"163": 10000})
	casoInfo("info_cuota_sin_base_bi", map[string]Centimos{"182": 2100})
	for _, par := range [][2]string{{"142", "143"}, {"134", "135"}, {"145", "146"}, {"148", "149"}, {"160", "161"}, {"196", "197"}, {"163", "164"}, {"166", "167"}, {"175", "176"}, {"227", "228"}, {"178", "179"}, {"181", "182"}} {
		casoInfo("info_base_"+par[0], map[string]Centimos{par[0]: 10000})
		casoInfo("info_cuota_"+par[1], map[string]Centimos{par[1]: 400})
		casoInfo("info_signo_"+par[0], map[string]Centimos{par[0]: 10000, par[1]: -400})
	}
	dCompleta := base()
	dCompleta.RegimenEspecialSexies = true
	dCompleta.Casillas["26"] = Importe{Centimos: 10000, Presente: true}
	dCompleta.Casillas["142"] = Importe{Centimos: 10000, Presente: true}
	dCompleta.Casillas["143"] = Importe{Centimos: 5000, Presente: true}
	casos["completa_error_previo_bloquea_tipo_info"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: dCompleta}
	dCompleta = base()
	dCompleta.Casillas["142"] = Importe{Centimos: 10000, Presente: true}
	dCompleta.Casillas["143"] = Importe{Centimos: -400, Presente: true}
	dCompleta.Casillas["160"] = Importe{Centimos: 10000, Presente: true}
	dCompleta.Casillas["161"] = Importe{Centimos: 5000, Presente: true}
	casos["completa_error_info_bloquea_signos_y_tipos"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: dCompleta}
	dCompleta = base()
	dCompleta.Casillas["142"] = Importe{Centimos: 10000, Presente: true}
	dCompleta.Casillas["160"] = Importe{Centimos: 10000, Presente: true}
	dCompleta.Casillas["161"] = Importe{Centimos: -400, Presente: true}
	casos["completa_info_incompleta_bloquea_signos"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: dCompleta}
	dCompleta = base()
	dCompleta.Declarante.NIF = "B12345678"
	casos["presentacion_juridica_completa"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: dCompleta, contexto: ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "1"}}
	dCompleta = base()
	dCompleta.Declarante.NIF = "B12345678"
	dCompleta.Casillas["113"] = Importe{Centimos: 10000, Presente: true}
	casos["presentacion_juridica_error_previo"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: dCompleta, contexto: ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "1"}}
	dCompleta = base()
	dCompleta.Casillas["113"] = Importe{Centimos: 10000, Presente: true}
	casos["presentacion_fisica_devolucion"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: dCompleta, contexto: ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "1"}}
	dCompleta = base()
	dCompleta.Declarante.NIF = "B12345678"
	dCompleta.Casillas["113"] = Importe{Centimos: 10000, Presente: true}
	casos["presentacion_gran_empresa_devolucion"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: dCompleta, contexto: ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "1", GranEmpresa: true}}
	casoCaja := func(nombre string, regimen, destinatario bool, valores map[string]Centimos) {
		d := base()
		d.CriterioCaja = regimen
		d.Marcas["4"] = destinatario
		for codigo, valor := range valores {
			d.Casillas[codigo] = Importe{Centimos: valor, Presente: true}
		}
		casos[nombre] = struct {
			declaracion Declaracion
			contexto    ContextoValidacionFiscal
		}{declaracion: d}
	}
	casoCaja("caja_sujeto_base_sin_regimen", false, false, map[string]Centimos{"130": 10000})
	casoCaja("caja_sujeto_cuota_sin_regimen", false, false, map[string]Centimos{"131": 10000})
	casoCaja("caja_dest_base_sin_marca", false, false, map[string]Centimos{"132": 10000})
	casoCaja("caja_dest_cuota_sin_marca", false, false, map[string]Centimos{"133": 10000})
	casoCaja("caja_dest_cuota_con_marca", false, true, map[string]Centimos{"133": 10000})
	casoCaja("caja_sujeto_limite", false, false, map[string]Centimos{"130": 1000000000000000})
	casoCaja("caja_regimen_activo", true, false, map[string]Centimos{"130": 10000, "131": 10000})
	casoDev := func(nombre string, valores map[string]Centimos) {
		d := base()
		d.RegimenEspecialSexies = true
		for codigo, valor := range valores {
			d.Casillas[codigo] = Importe{Centimos: valor, Presente: true}
		}
		casos[nombre] = struct {
			declaracion Declaracion
			contexto    ContextoValidacionFiscal
		}{declaracion: d}
	}
	for _, par := range [][2]string{{"26", "27"}, {"55", "56"}, {"57", "58"}, {"28", "29"}, {"30", "31"}} {
		casoDev("dev_base_"+par[0], map[string]Centimos{par[0]: 10000})
		casoDev("dev_cuota_"+par[1], map[string]Centimos{par[1]: 400})
		casoDev("dev_signo_"+par[0], map[string]Centimos{par[0]: 10000, par[1]: -400})
	}
	casoDev("dev_limite_base_26", map[string]Centimos{"26": 1000000000000000})
	casoDev("dev_limite_cuota_27", map[string]Centimos{"27": 1000000000000000})
	for _, par := range [][2]string{{"81", "82"}, {"83", "84"}, {"85", "86"}, {"89", "90"}} {
		casoInfo("otros_volumen_sin_porcentaje_"+par[0], map[string]Centimos{par[0]: 10000})
		otrosPorcentaje := base()
		otrosPorcentaje.Porcentajes["88"] = 50000
		otrosPorcentaje.Porcentajes[par[1]] = 50000
		casos["otros_porcentaje_sin_volumen_"+par[1]] = struct {
			declaracion Declaracion
			contexto    ContextoValidacionFiscal
		}{declaracion: otrosPorcentaje}
		casoInfo("otros_volumen_negativo_"+par[0], map[string]Centimos{par[0]: -100})
		casoInfo("otros_volumen_limite_"+par[0], map[string]Centimos{par[0]: 1000000000000000})
	}
	casoInfo("otros_volumen_biz_limite", map[string]Centimos{"87": 1000000000000000})
	casoResultado := func(nombre string, valores map[string]Centimos, grupo, registro, complementaria bool) {
		d := base()
		d.GrupoEntidades = grupo
		d.Marcas["80"] = registro
		d.Complementaria = complementaria
		for codigo, valor := range valores {
			d.Casillas[codigo] = Importe{Centimos: valor, Presente: true}
		}
		casos[nombre] = struct {
			declaracion Declaracion
			contexto    ContextoValidacionFiscal
		}{declaracion: d, contexto: ContextoValidacionFiscal{TieneCuentaDevolucion: true}}
	}
	casoResultado("resultado_grupo_con_importe", map[string]Centimos{"110": 100}, true, true, false)
	casoResultado("resultado_registro_con_importe", map[string]Centimos{"114": 100}, false, true, false)
	casoResultado("resultado_compensar_negativo", map[string]Centimos{"112": -100}, false, false, false)
	casoResultado("resultado_devuelto_negativo", map[string]Centimos{"113": -100}, false, false, false)
	casoResultado("resultado_ingresado_negativo", map[string]Centimos{"114": -100}, false, false, false)
	casoResultado("resultado_previo_ingresado_negativo", map[string]Centimos{"115": -100}, false, false, false)
	casoResultado("resultado_previo_devuelto_negativo", map[string]Centimos{"116": -100}, false, false, false)
	casoResultado("resultado_deuda_negativa", map[string]Centimos{"117": -100}, false, false, false)
	casoResultado("resultado_resultado_limite", map[string]Centimos{"110": 1000000000000000}, false, false, false)
	casoResultado("resultado_compensar_limite_9", map[string]Centimos{"112": 100000000000}, false, false, false)
	casoResultado("resultado_deuda_limite_9", map[string]Centimos{"117": 100000000000}, false, false, false)
	casoResultado("resultado_complementaria_deuda_negativa", map[string]Centimos{"114": 10000, "117": -100}, false, false, true)
	for _, codigo := range []string{"200", "213", "214", "215", "216", "217", "220", "223"} {
		casoInfo("operaciones_negativo_"+codigo, map[string]Centimos{codigo: -100})
		casoInfo("operaciones_limite_"+codigo, map[string]Centimos{codigo: 1000000000000000})
	}
	for _, par := range [][2]string{{"20", "21"}, {"51", "52"}, {"22", "23"}, {"24", "25"}, {"32", "33"}, {"34", "35"}, {"36", "37"}, {"38", "39"}} {
		casoInfo("comun_base_"+par[0], map[string]Centimos{par[0]: 10000})
		casoInfo("comun_cuota_"+par[1], map[string]Centimos{par[1]: 400})
		casoInfo("comun_signo_"+par[0], map[string]Centimos{par[0]: 10000, par[1]: -400})
		casoInfo("comun_limite_base_"+par[0], map[string]Centimos{par[0]: 1000000000000000})
		casoInfo("comun_limite_cuota_"+par[1], map[string]Centimos{par[1]: 1000000000000000})
	}
	casos["territorio_valido"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: base()}
	d := base()
	d.Porcentajes["88"] = 60000
	casos["territorio_total_60"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Porcentajes["88"] = 34567
	d.Porcentajes["84"] = 65433
	casos["territorio_tres_decimales"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Porcentajes["88"] = 50000
	d.Porcentajes["84"] = 50000
	d.Casillas["87"] = Importe{Centimos: 10000, Presente: true}
	casos["territorio_volumen_incongruente"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["130"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["131"] = Importe{Centimos: 12000, Presente: true}
	casos["caja_sin_regimen"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Marcas["4"] = true
	casos["caja_destinatario_vacio"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Resumen: true}}
	d = base()
	d.Casillas["218"] = Importe{Centimos: -100, Presente: true}
	casos["volumen_negativo"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["24"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["25"] = Importe{Centimos: 2100, Presente: true}
	casos["volumen_cero_con_iva"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Resumen: true}}
	d = base()
	d.Marcas["5"] = true
	d.Marcas["6"] = true
	casos["prorrata_opcion_y_revocacion"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Marcas["80"] = true
	d.Casillas["110"] = Importe{Centimos: 500, Presente: true}
	casos["resultado_registro_mensual"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Complementaria = true
	d.Casillas["114"] = Importe{Centimos: 10000, Presente: true}
	casos["complementaria_deuda_cero"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["113"] = Importe{Centimos: 5000, Presente: true}
	casos["devolucion_sin_cuenta"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["110"] = Importe{Centimos: -100, Presente: true}
	casos["resultado_negativo_sin_tipo"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["110"] = Importe{Centimos: -100, Presente: true}
	d.TipoResultado = "C"
	casos["resultado_compensar_aviso"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Resumen: true}}
	d = base()
	d.Casillas["113"] = Importe{Centimos: 100000000000, Presente: true}
	casos["devolucion_limite"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{TieneCuentaDevolucion: true}}
	d = base()
	d.Casillas["200"] = Importe{Centimos: -100, Presente: true}
	casos["volumen_partida_negativa"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["91"] = Importe{Centimos: -100, Presente: true}
	casos["territorio_volumen_negativo"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.ProrrataGeneral = true
	d.Marcas["193"] = true
	casos["prorrata_porcentaje_vacio"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Resumen: true}}
	d = base()
	d.Porcentajes["195"] = 35000
	d.PorcentajeProrrataImpresion = 35
	casos["prorrata_porcentaje_sin_marca"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["66"] = Importe{Centimos: 3000, Presente: true}
	casos["existencias_omitidas"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["66"] = Importe{Centimos: 3000, Presente: true}
	d.Casillas["60"] = Importe{Centimos: 3000, Presente: true}
	d.Casillas["192"] = Importe{Centimos: 2000, Presente: true}
	d.SinExistencias = true
	casos["deduccion_resumen_diferente"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Resumen: true}}
	d = base()
	d.Casillas["24"] = Importe{Centimos: 100000, Presente: true}
	d.Casillas["25"] = Importe{Centimos: 21000, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 100, Presente: true}
	casos["volumen_iva_supera_tolerancia"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.RegimenEspecialSexies = true
	d.Casillas["26"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["27"] = Importe{Centimos: 5000, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["intragrupo_tipo_incorrecto"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.RegimenEspecialSexies = true
	d.Casillas["26"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["27"] = Importe{Centimos: 499, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["intragrupo_tolerancia_un_euro"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["26"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["27"] = Importe{Centimos: 400, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["intragrupo_sin_regimen"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["142"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["143"] = Importe{Centimos: 5000, Presente: true}
	casos["informacion_tipo_incorrecto"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["142"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["143"] = Importe{Centimos: 499, Presente: true}
	casos["informacion_tolerancia_un_euro"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["60"] = Importe{Centimos: 1000000000000000, Presente: true}
	casos["deducible_importe_limite"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.RegimenEspecialSexies = true
	d.Casillas["26"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["27"] = Importe{Centimos: -400, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["intragrupo_signo"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.RegimenEspecialSexies = true
	d.Casillas["26"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["intragrupo_base_sin_cuota"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.RegimenEspecialSexies = true
	d.Casillas["27"] = Importe{Centimos: 400, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["intragrupo_cuota_sin_base"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.RegimenEspecialSexies = true
	d.Casillas["26"] = Importe{Centimos: 1000000000000000, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 1000000000000000, Presente: true}
	casos["intragrupo_importe_limite"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.SinActividad = true
	d.ProrrataGeneral = true
	d.ProrrataEspecial = true
	casos["inactividad_con_prorratas"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.TributacionCeroBizkaia = true
	casos["tributacion_cero_porcentaje_informado"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["113"] = Importe{Centimos: 10000, Presente: true}
	casos["presentacion_individual_tipo_dos"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "2"}}
	casos["presentacion_individual_tipo_uno"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "1"}}
	casos["presentacion_colectiva"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "2", Colectiva: true, TieneCuentaDevolucion: true}}
	d = base()
	d.Complementaria = true
	d.Casillas["113"] = Importe{Centimos: 10000, Presente: true}
	casos["complementaria_devolucion_sin_previa"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{TieneCuentaDevolucion: true}}
	d = base()
	d.Casillas["112"] = Importe{Centimos: -100, Presente: true}
	casos["compensacion_negativa"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.RegimenEspecialSexies = true
	d.Casillas["55"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["56"] = Importe{Centimos: 500, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["intragrupo_cinco_no_vigente"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	casos["facturas_ausentes"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{ComprobarFacturas: true}}
	d = base()
	d.SinActividad = true
	casos["facturas_ausentes_sin_actividad"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{ComprobarFacturas: true}}
	d = base()
	d.Facturas.Emitidas = []RangoFacturas{{Serie: "A", Inicio: 1, Fin: 3}, {Serie: "A", Inicio: 1, Fin: 2}}
	casos["facturas_serie_duplicada"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{ComprobarFacturas: true}}
	d = base()
	d.Facturas.Emitidas = []RangoFacturas{{Inicio: 1, Fin: 2}}
	casos["facturas_serie_obligatoria"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{ComprobarFacturas: true}}
	d = base()
	d.Facturas.Emitidas = []RangoFacturas{{Serie: "A", Inicio: 3, Fin: 2}}
	casos["facturas_rango_invertido"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{ComprobarFacturas: true}}
	d = base()
	d.Facturas.Emitidas = []RangoFacturas{{}, {Serie: "B", Inicio: 1, Fin: 2}}
	casos["facturas_salto_primera_linea"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{ComprobarFacturas: true}}
	d = base()
	d.Facturas.Emitidas = []RangoFacturas{{Serie: "123456789", Inicio: 1, Fin: 2}}
	casos["facturas_serie_larga"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{ComprobarFacturas: true}}
	d = base()
	d.Casillas["24"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["25"] = Importe{Centimos: 2100, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	d.Facturas.Recibidas = []RangoFacturas{{Serie: "R", Inicio: 1, Fin: 2}}
	casos["facturas_devengado_sin_emitidas"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{ComprobarFacturas: true}}
	d = base()
	d.Casillas["66"] = Importe{Centimos: 3000, Presente: true}
	d.Casillas["60"] = Importe{Centimos: 3000, Presente: true}
	d.Casillas["192"] = Importe{Centimos: 3000, Presente: true}
	d.SinExistencias = true
	d.Facturas.Emitidas = []RangoFacturas{{Serie: "E", Inicio: 1, Fin: 2}}
	casos["facturas_deducible_sin_recibidas"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{ComprobarFacturas: true}}
	d = base()
	d.Facturas.MarcaNoExisten = true
	casos["facturas_marca_no_existen"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{ComprobarFacturas: true}}
	d = base()
	d.Casillas["20"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["21"] = Importe{Centimos: 5000, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["comun_rg4_tipo_fuera"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["20"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["21"] = Importe{Centimos: 499, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["comun_rg4_tolerancia"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["20"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["21"] = Importe{Centimos: -400, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["comun_rg4_signo"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["34"] = Importe{Centimos: 10000, Presente: true}
	d.Casillas["35"] = Importe{Centimos: 500, Presente: true}
	d.Casillas["218"] = Importe{Centimos: 10000, Presente: true}
	casos["comun_recargo_tipo_fuera"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["40"] = Importe{Centimos: 10000, Presente: true}
	casos["comun_adquisicion_no_deducible"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d}
	d = base()
	d.Casillas["41"] = Importe{Centimos: 2100, Presente: true}
	d.Casillas["63"] = Importe{Centimos: 3000, Presente: true}
	d.Casillas["192"] = Importe{Centimos: 3000, Presente: true}
	casos["comun_deducible_supera_devengado"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Resumen: true}}
	d = base()
	d.Declarante.NIF = "B12345678"
	casos["presentacion_juridica_telematica"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "1"}}
	d = base()
	d.Declarante.NIF = "B12345678"
	casos["presentacion_gran_empresa"] = struct {
		declaracion Declaracion
		contexto    ContextoValidacionFiscal
	}{declaracion: d, contexto: ContextoValidacionFiscal{Presentacion: true, TipoPresentacion: "1", GranEmpresa: true}}
	for nombre := range esperados {
		if _, ok := casos[nombre]; !ok {
			t.Errorf("caso Java %s sin entrada Go", nombre)
		}
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			e := esperados[nombre]
			resultado := EvaluarFiscal(caso.declaracion, caso.contexto)
			codigos := func(incidencias []Incidencia) []string {
				var out []string
				for _, i := range incidencias {
					out = append(out, i.Codigo)
				}
				return out
			}
			if got := codigos(resultado.Errores); !reflect.DeepEqual(got, e.errores) {
				t.Errorf("errores = %v; Java = %v", got, e.errores)
			}
			if got := codigos(resultado.Avisos); !reflect.DeepEqual(got, e.avisos) {
				t.Errorf("avisos = %v; Java = %v", got, e.avisos)
			}
		})
	}
}
