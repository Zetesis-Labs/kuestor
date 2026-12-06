package web

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"strings"

	"github.com/Zetesis-Labs/kuestor/internal/lroeapi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// conFijos añade a los argumentos los valores que la herramienta fija y quien llama no elige.
func conFijos(fijos map[string]any, ejecutar func(context.Context, contextoMCP, argumentos) (*mcp.CallToolResult, error)) func(context.Context, contextoMCP, argumentos) (*mcp.CallToolResult, error) {
	return func(ctx context.Context, c contextoMCP, args argumentos) (*mcp.CallToolResult, error) {
		todos := argumentos{}
		for nombre, valor := range args {
			todos[nombre] = valor
		}
		for nombre, valor := range fijos {
			todos[nombre], _ = json.Marshal(valor)
		}
		return ejecutar(ctx, c, todos)
	}
}

const (
	notaCarpeta  = "Carpeta del expediente de envío, tal como la devuelve la preparación o «lroe_envios» (originales/lroe/envios/<momento>-<nombre>)."
	notaNombre   = "Nombre corto del expediente: minúsculas, cifras y guiones, hasta 46 caracteres."
	notaHuella   = "Huella de la anotación tal como se revisó; si el LROE cambió desde entonces, se rechaza y hay que volver a leer."
	notaImporte  = "Decimal con punto y dos decimales, por ejemplo 121.00."
	notaPreparar = " Preparar no envía nada: crea el expediente con su petición validada contra el esquema oficial y, cuando hace falta, una semilla que solo sirve para ensayar en el entorno de pruebas. Después se ensaya con «lroe_ensayar_envio»; el envío real lo acciona el titular en el panel."
)

func herramientasDelLROE() []herramienta {
	ejercicio := map[string]any{"ejercicio": txt("Ejercicio, cuatro cifras.")}
	identidad := map[string]any{"nombre": txt(notaNombre), "ejercicio": txt("Ejercicio, cuatro cifras."), "nota": txt("Motivo documentado de la actuación.")}
	revisada := con(identidad, map[string]any{"clave": txt("Clave de la anotación."), "huella": txt(notaHuella)})
	linea := map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"},
		"description": "Campos de la línea, todos como texto: Epigrafe, BienAfectoIRPFYOIVA (I bien de inversión afecto, R bien afecto que no es de inversión, N ninguno), Concepto (obligatorio con N; no se pone con I o R), ReferenciaBien (obligatoria con I o R), InversionSujetoPasivo (S o N), OperacionEnRecargoDeEquivalenciaORegimenSimplificado (E, S o N), BaseImponible, TipoImpositivo (0.00, 2.00, 4.00, 5.00, 7.50, 10.00, 21.00), CuotaIVASoportada, CuotaIVADeducible, ImporteGastoIRPF. Importes con punto y dos decimales."}
	factura := obj("Datos de la factura. En «guardar» puede estar incompleta; en «preparar» se valida entera con las reglas de Batuz.", map[string]any{
		"emisor_nif":       txt("NIF español del emisor (9 caracteres). O este o «emisor_id», no los dos."),
		"emisor_id":        txt("Identificador de un emisor extranjero."),
		"emisor_tipo_id":   enu("Tipo del identificador extranjero: 02 NIF-IVA, 03 pasaporte, 04 documento del país de residencia, 05 certificado de residencia, 06 otro.", "02", "03", "04", "05", "06"),
		"emisor_pais":      txt("País del emisor (código de dos letras); obligatorio con los tipos 03 a 06."),
		"emisor_nombre":    txt("Nombre o razón social del emisor."),
		"serie":            txt("Serie de la factura, si tiene."),
		"numero":           txt("Número de la factura."),
		"fecha_expedicion": txt("AAAA-MM-DD."),
		"fecha_operacion":  txt("AAAA-MM-DD, solo si es distinta de la de expedición."),
		"fecha_recepcion":  txt("AAAA-MM-DD; su año es el ejercicio del libro."),
		"tipo_factura":     enu("F1 con destinatario identificado, F2 simplificada, F3 sustitución de simplificadas, F4 asiento resumen, F5 importación con DUA, F6 otros justificantes, LC liquidación complementaria de aduanas.", "F1", "F2", "F3", "F4", "F5", "F6", "LC"),
		"clave":            txt("Clave de régimen: 01 general, 09 adquisición intracomunitaria (exige emisor con NIF-IVA, tipo 02), 12 arrendamiento de local, 13 importación sin DUA…"),
		"descripcion":      txt("Descripción de la operación, hasta 250 caracteres."),
		"importe_total":    txt("Total de la factura: suma de bases y cuotas soportadas de sus líneas. " + notaImporte),
		"lineas":           lista("Una línea por base y tipo de IVA.", linea),
		"rectificativa":    libre("Solo en rectificativas: codigo (R1 a R5), tipo (I por diferencias, S por sustitución), base_rectificada, cuota_rectificada y rectificadas [{serie, numero, fecha}]."),
		"nota":             txt("Nota libre; no va a Hacienda."),
	})
	recibida := map[string]any{
		"ruta":      txt("Ruta del PDF ya subido, en originales/facturas-recibidas/."),
		"sha256":    txt("SHA-256 del PDF, el que devolvió la subida o da «facturas_recibidas»."),
		"revision":  txt("Revisión vigente del borrador de esa ruta: vacía si aún no tiene, o la que devolvió el último «factura_recibida_guardar»."),
		"ejercicio": txt("Ejercicio del libro, cuatro cifras: el año de la fecha de recepción."),
		"factura":   factura,
	}
	return []herramienta{
		{nombre: "lroe_sincronizar", titulo: "Consultar el LROE e importarlo", escribe: true,
			descripcion: "Consulta en Batuz todo lo anotado en el LROE del obligado (todos los subcapítulos de los ejercicios en uso), lo guarda como original e importa si algo cambió. Con «desde» consulta además todos los ejercicios desde ese hasta el actual, por ejemplo para traer años que aún no están. Es una consulta: no escribe nada en Hacienda. Usa el certificado con la contraseña guardada por el titular; si no hay, lo dice. Puede tardar minutos.",
			parametros: map[string]any{"desde": map[string]any{"type": "integer",
				"description": "Primer ejercicio que consultar, cuatro cifras; hasta diez antes del actual. Sin él, los ejercicios en uso."}},
			ejecutar: porRuta(http.MethodPost, "lroe/sincronizar")},
		{nombre: "lroe_pendientes", titulo: "Gastos recurrentes que faltan en el LROE",
			descripcion: "Los gastos sin factura (subcapítulo 2.2) que las reglas recurrentes de asistencia/recurrentes.json esperan a fecha de hoy y que en el LROE faltan, están anulados o difieren de importe.",
			parametros:  conRecorte(nil), ejecutar: porRuta(http.MethodGet, "lroe/pendientes")},
		{nombre: "lroe_facturas_anotadas", titulo: "Facturas recibidas anotadas (2.1) y sus ajustes",
			descripcion: "Las facturas recibidas de un ejercicio tal como constan en la última consulta del LROE, cada una con su «clave», su «huella», sus líneas y el ajuste decidido (estado sin_ajuste, pendiente, aplicado o no_vale, con el antes y el después de cada campo). «opciones» trae las listas oficiales de Concepto y demás. Es grande: usa «campo» facturas con «contiene» (emisor, número) y «limite».",
			parametros:  conRecorte(ejercicio), requeridos: []string{"ejercicio"}, ejecutar: porRuta(http.MethodGet, "lroe/ajustes/{ejercicio}")},
		{nombre: "lroe_ajustar_factura", titulo: "Decidir el ajuste de una factura anotada", escribe: true,
			descripcion: "Guarda (o quita) lo que hay que cambiar de una factura recibida ya anotada en el 2.1: calificación (Concepto, BienAfectoIRPFYOIVA, ReferenciaBien, Epigrafe), IVA deducible, gasto en IRPF, fechas o, con «correccion», los importes. Solo guarda la decisión; el expediente se prepara después con «lroe_preparar_ajustes». Sin líneas, fechas ni corrección se quita el ajuste. Un ajuste que Batuz rechazaría no se guarda y se dice por qué.",
			parametros: con(ejercicio, map[string]any{
				"clave": txt("Clave de la factura (2.1|NIF|serie|número|fecha), de «lroe_facturas_anotadas»."),
				"lineas": lista("Cambios por línea. Un valor vacío quita el campo.", obj("", map[string]any{
					"linea":  num("Número de línea, desde 1."),
					"campos": map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "Campos que cambian: Epigrafe, BienAfectoIRPFYOIVA, Concepto, ReferenciaBien, OperacionEnRecargoDeEquivalenciaORegimenSimplificado, CuotaIVADeducible, ImporteGastoIRPF; con «correccion», también BaseImponible, TipoImpositivo y CuotaIVASoportada."}}, "linea", "campos")),
				"nota":            txt("Motivo; obligatorio si se cambian fechas, con su fuente."),
				"fecha_recepcion": txt("Nueva fecha de recepción, AAAA-MM-DD, dentro del mismo ejercicio."),
				"fecha_operacion": txt("Nueva fecha de operación, AAAA-MM-DD; vacía la quita."),
				"correccion":      boo("Corrección explícita de importes."),
				"importe_total":   txt("Nuevo total, solo con «correccion». " + notaImporte),
			}),
			requeridos: []string{"ejercicio", "clave"}, ejecutar: porRuta(http.MethodPost, "lroe/ajustes/{ejercicio}")},
		{nombre: "lroe_gastos_sin_factura", titulo: "Gastos sin factura anotados (2.2)",
			descripcion: "Los gastos sin factura de un ejercicio según la última consulta del LROE, con su clave, huella, estado e importe.",
			parametros:  conRecorte(ejercicio), requeridos: []string{"ejercicio"}, ejecutar: porRuta(http.MethodGet, "lroe/gastos-sin-factura/{ejercicio}")},
		{nombre: "lroe_bienes", titulo: "Bienes anotados (capítulo 3)",
			descripcion: "Los bienes afectos y de inversión del capítulo 3 de un ejercicio, con sus campos, su huella y las facturas que los citan; «campos» describe qué campos admite cada subcapítulo (3.1 alta, 3.2 mejora, 3.3 baja, 3.4 regularización) y «operaciones» qué se puede hacer.",
			parametros:  conRecorte(ejercicio), requeridos: []string{"ejercicio"}, ejecutar: porRuta(http.MethodGet, "lroe/bienes/{ejercicio}")},
		{nombre: "facturas_recibidas", titulo: "Entrada de facturas recibidas",
			descripcion: "Los PDF de facturas recibidas subidos a originales/facturas-recibidas/, cada uno con su estado (nuevo, borrador, preparado, enviado…), su «sha256», su «revision», los datos guardados y la carpeta de su expediente si ya se preparó. «opciones» trae las listas oficiales de Concepto, bien afecto y régimen.",
			parametros:  conRecorte(nil), ejecutar: porRuta(http.MethodGet, "lroe/recibidas")},
		{nombre: "factura_recibida_guardar", titulo: "Guardar el borrador de una factura recibida", escribe: true,
			descripcion: "Guarda los datos tecleados de una factura recibida cuyo PDF ya está subido (con «pedir_subida» a originales/facturas-recibidas/<nombre>.pdf). Puede estar incompleta. No escribe en Hacienda. Devuelve la «revision» nueva, que hay que pasar en la siguiente llamada. Kuestor no lee los campos del PDF: los pones tú a partir del documento (bájalo con «pedir_descarga» si no lo tienes) y de «lroe_facturas_anotadas» para copiar la calificación de otra factura del mismo proveedor.",
			parametros:  recibida, requeridos: []string{"ruta", "sha256", "revision"},
			ejecutar: conFijos(map[string]any{"accion": "guardar"}, porRuta(http.MethodPost, "lroe/recibidas"))},
		{nombre: "factura_recibida_preparar", titulo: "Preparar el alta de una factura recibida", escribe: true,
			descripcion: "Valida la factura entera con las reglas de Batuz y el esquema oficial y prepara el expediente de alta en el subcapítulo 2.1, enlazado a su PDF. Rechaza una factura que ya esté en el libro o en otro expediente. Devuelve en «expediente» la carpeta que se ensaya con «lroe_ensayar_envio». Para cambiar una factura ya preparada hay que retirar antes su expediente con «lroe_retirar».",
			parametros:  recibida, requeridos: []string{"ruta", "sha256", "revision", "ejercicio", "factura"},
			ejecutar: conFijos(map[string]any{"accion": "preparar"}, porRuta(http.MethodPost, "lroe/recibidas"))},
		{nombre: "lroe_preparar_pendientes", titulo: "Preparar gastos recurrentes que faltan", escribe: true,
			descripcion: "Prepara el alta (A00) de los gastos sin factura que las reglas recurrentes esperan y faltan, o la modificación (M00) de los anulados o con otro importe. Excluye lo aceptado en la cola." + notaPreparar,
			parametros: map[string]any{"nombre": txt(notaNombre), "operacion": enu("A00 alta de lo que falta; M00 modificación de lo anulado o distinto.", "A00", "M00"),
				"regla": txt("Solo las pendientes de esta regla."), "hasta": txt("Solo hasta este mes, AAAA-MM."), "ejercicio": txt("Obligatorio si las pendientes abarcan varios ejercicios.")},
			requeridos: []string{"nombre"}, ejecutar: conFijos(map[string]any{"tipo": ""}, porRuta(http.MethodPost, "lroe/preparar"))},
		{nombre: "lroe_preparar_ajustes", titulo: "Preparar los ajustes pendientes del 2.1", escribe: true,
			descripcion: "Convierte en un expediente de modificación todos los ajustes pendientes de las facturas recibidas de un ejercicio (los de «lroe_ajustar_factura»). No prepara nada si alguno no vale o cita un bien sin alta en el 3.1." + notaPreparar,
			parametros:  map[string]any{"nombre": txt(notaNombre), "ejercicio": txt("Ejercicio, cuatro cifras.")},
			requeridos:  []string{"nombre", "ejercicio"}, ejecutar: conFijos(map[string]any{"tipo": "ajustes"}, porRuta(http.MethodPost, "lroe/preparar"))},
		{nombre: "lroe_preparar_anulacion", titulo: "Preparar la anulación de una anotación", escribe: true,
			descripcion: "Prepara la anulación (AN0) de una factura recibida del 2.1 o de un gasto sin factura del 2.2 que está en vigor, por duplicada o errónea." + notaPreparar,
			parametros:  con(revisada, map[string]any{"subcapitulo": enu("Dónde está la anotación.", "2.1", "2.2")}),
			requeridos:  []string{"subcapitulo", "nombre", "ejercicio", "clave", "huella", "nota"}, ejecutar: prepararAnulacion},
		{nombre: "lroe_preparar_modificacion_gasto", titulo: "Preparar el cambio de importe de un gasto sin factura", escribe: true,
			descripcion: "Prepara la modificación del importe de un gasto sin factura (2.2) en vigor, sin cambiar su identidad." + notaPreparar,
			parametros:  con(revisada, map[string]any{"importe": txt("Nuevo importe, distinto de cero. " + notaImporte)}),
			requeridos:  []string{"nombre", "ejercicio", "clave", "huella", "nota", "importe"},
			ejecutar:    conFijos(map[string]any{"tipo": "modificacion_2_2"}, porRuta(http.MethodPost, "lroe/preparar"))},
		{nombre: "lroe_preparar_traslado", titulo: "Preparar el traslado de una factura a otro ejercicio", escribe: true,
			descripcion: "Prepara mover una factura recibida al libro de otro ejercicio: la anulación en el origen y el alta en el destino, enlazadas (ADR 0012). El alta real del destino queda bloqueada hasta que el origen conste anulado." + notaPreparar,
			parametros:  con(revisada, map[string]any{"fecha_recepcion_destino": txt("Fecha de recepción en el destino, AAAA-MM-DD; su año es el ejercicio de destino.")}),
			requeridos:  []string{"nombre", "ejercicio", "clave", "huella", "nota", "fecha_recepcion_destino"},
			ejecutar:    conFijos(map[string]any{"tipo": "traslado_2_1"}, porRuta(http.MethodPost, "lroe/preparar"))},
		{nombre: "lroe_preparar_lote", titulo: "Preparar una misma operación sobre varias anotaciones", escribe: true,
			descripcion: "Prepara en un solo expediente la misma operación sobre varias anotaciones de un ejercicio: ajustes_2_1 (los ajustes pendientes de esas facturas), anulacion_2_1, modificacion_2_2 (con «importe» por fila) o anulacion_2_2. Todo o nada." + notaPreparar,
			parametros: con(identidad, map[string]any{
				"operacion_lote": enu("Operación.", "ajustes_2_1", "anulacion_2_1", "modificacion_2_2", "anulacion_2_2"),
				"seleccion": lista("De 1 a 1000 anotaciones.", obj("", map[string]any{"clave": txt("Clave de la anotación."), "huella": txt(notaHuella),
					"importe": txt("Nuevo importe, solo en modificacion_2_2.")}, "clave", "huella")),
			}),
			requeridos: []string{"nombre", "ejercicio", "nota", "operacion_lote", "seleccion"},
			ejecutar:   conFijos(map[string]any{"tipo": "lote"}, porRuta(http.MethodPost, "lroe/preparar"))},
		{nombre: "lroe_preparar_bien", titulo: "Preparar una actuación sobre un bien", escribe: true,
			descripcion: "Prepara el alta (A00), la modificación (M00) o la anulación (AN0) de una anotación del capítulo 3: 3.1 alta del bien, 3.2 mejora, 3.3 baja, 3.4 regularización. En un alta van todos los «campos» y no hay clave ni huella; en una modificación, solo los campos que cambian (vacío borra) con la clave y la huella de «lroe_bienes»; en una anulación, sin campos. Los nombres y opciones de los campos están en «lroe_bienes» › campos." + notaPreparar,
			parametros: con(identidad, map[string]any{
				"subcapitulo": enu("Subcapítulo.", "3.1", "3.2", "3.3", "3.4"),
				"operacion":   enu("Operación.", "A00", "M00", "AN0"),
				"campos":      map[string]any{"type": "object", "additionalProperties": map[string]any{"type": "string"}, "description": "Campos del bien, por su nombre oficial (ReferenciaBien, FechaOperacion, Titulo, TipoBien, Epigrafe, DatosBien/Otro/DescripcionAdicional…)."},
				"clave":       txt("Clave de la anotación (3.1|referencia…), solo en M00 y AN0."),
				"huella":      txt(notaHuella + " Solo en M00 y AN0."),
			}),
			requeridos: []string{"nombre", "ejercicio", "nota", "subcapitulo", "operacion"},
			ejecutar:   conFijos(map[string]any{"tipo": "bien"}, porRuta(http.MethodPost, "lroe/preparar"))},
		{nombre: "lroe_preparar_gasto_sin_factura", titulo: "Preparar el alta de un gasto sin factura", escribe: true,
			descripcion: "Prepara el alta (A00) en el subcapítulo 2.2 de un gasto sin factura que no sale de una regla recurrente, como una compra a un particular, con los justificantes que lo acreditan: el resguardo de la compra, el cargo del pago o un recibí. Antes sube cada justificante con «pedir_subida» a " + lroeapi.CarpetaJustificantesSinFactura + "/<nombre> (PDF, PNG o JPEG) y usa la ruta y el sha256 que devuelve la subida. Sin «linea», Kuestor usa la primera libre de esa fecha, epígrafe y concepto según la última consulta del LROE y los expedientes vigentes (sincroniza antes si no hay consulta). Un justificante acredita un solo gasto. Un gasto sin factura no lleva IVA deducible: solo el importe del gasto IRPF." + notaPreparar,
			parametros: map[string]any{
				"ejercicio":   txt("Ejercicio, cuatro cifras: el año de la fecha de operación."),
				"descripcion": txt("Qué se compró, a quién y cómo se pagó, hasta 250 caracteres. Queda como título y motivo del expediente; no va a Hacienda."),
				"gasto": obj("El gasto tal como va al LROE.", map[string]any{
					"fecha_operacion": txt("AAAA-MM-DD, la de la compra o el pago."),
					"epigrafe":        txt("Epígrafe de la actividad, el mismo que en el resto del libro."),
					"concepto":        txt("Concepto del gasto (las listas oficiales están en «facturas_recibidas» › opciones › Concepto; 602 otros aprovisionamientos, 629 otros servicios…). No admite los que exigen referencia de bien (621, 622, 680, 681, 682)."),
					"importe":         txt("Importe del gasto IRPF. " + notaImporte),
					"linea":           num("Línea, de 1 a 99. Solo si hay que fijarla; si no, la primera libre."),
				}, "fecha_operacion", "epigrafe", "concepto", "importe"),
				"justificantes": lista("De uno a diez justificantes ya subidos.", obj("", map[string]any{
					"ruta":   txt("Ruta del justificante, en " + lroeapi.CarpetaJustificantesSinFactura + "/."),
					"sha256": txt("SHA-256 que devolvió la subida."),
				}, "ruta", "sha256")),
			},
			requeridos: []string{"ejercicio", "descripcion", "gasto", "justificantes"},
			ejecutar:   conFijos(map[string]any{"tipo": "sin_factura"}, porRuta(http.MethodPost, "lroe/preparar"))},
		{nombre: "lroe_envios", titulo: "Expedientes de envío al LROE",
			descripcion: "Resumen de todos los expedientes de escritura al LROE: carpeta, operación, subcapítulo, ejercicio, estado (preparado, enviado, parcial, rechazado, sin_respuesta, confirmado_por_consulta, retirado), si es una semilla solo de pruebas, y el resultado de sus ensayos y de su envío real. Usa «campo» envios con «contiene».",
			parametros:  conRecorte(nil), ejecutar: porRutaFija(http.MethodGet, "/archivo/datos/lroe-envios.json")},
		{nombre: "lroe_envio", titulo: "Ficha de un expediente de envío",
			descripcion: "La ficha completa de un expediente de envío: registros con sus cambios, ensayos en pruebas con su verificación, el envío real si lo hubo, conciliaciones, retirada y, si lo hay, el motivo que bloquea el envío real.",
			parametros:  conRecorte(map[string]any{"carpeta": txt(notaCarpeta)}), requeridos: []string{"carpeta"}, ejecutar: fichaDeEnvio},
		{nombre: "lroe_ensayar_envio", titulo: "Ensayar un expediente en el entorno de pruebas", escribe: true, titular: true,
			descripcion: "Envía un expediente preparado al entorno de pruebas de Batuz y verifica el resultado consultándolo. No toca el LROE real ni presenta nada: por MCP no hay envío real. Si el expediente tiene semilla (o semillas), ensáyala antes, en orden. Usa el certificado con la contraseña guardada por el titular. Un ensayo correcto y verificado es lo que después permite al titular enviar al real desde el panel. Si el expediente ya tiene «ensayo_valido» (en «lroe_envio» o «lroe_envios»), no lo repitas: Batuz contestará «Registro duplicado», que no le quita validez. Puede tardar hasta unos minutos.",
			parametros:  map[string]any{"carpeta": txt(notaCarpeta)}, requeridos: []string{"carpeta"},
			ejecutar: conFijos(map[string]any{"pruebas": true}, porRuta(http.MethodPost, "lroe/enviar"))},
		{nombre: "lroe_conciliar_envio", titulo: "Consultar el resultado de un envío sin respuesta", escribe: true, titular: true,
			descripcion: "Para un envío real que Batuz no contestó: consulta el LROE y contrasta lo solicitado con lo que consta, sin reenviar nada. Deja la evidencia en el expediente (confirmado por consulta, o sigue sin respuesta).",
			parametros:  map[string]any{"carpeta": txt(notaCarpeta)}, requeridos: []string{"carpeta"}, ejecutar: porRuta(http.MethodPost, "lroe/conciliar")},
		{nombre: "lroe_retirar", titulo: "Retirar un expediente de envío", escribe: true,
			descripcion: "Deja fuera de uso un expediente que no se envió al LROE real, con el motivo: ya no se puede ensayar ni enviar. No borra nada. Hace falta, por ejemplo, para rehacer una factura recibida ya preparada. Un envío real no se retira.",
			parametros:  map[string]any{"carpeta": txt(notaCarpeta), "motivo": txt("Por qué se retira.")}, requeridos: []string{"carpeta", "motivo"},
			ejecutar: porRuta(http.MethodPost, "lroe/retirar")},
	}
}

func prepararAnulacion(ctx context.Context, c contextoMCP, args argumentos) (*mcp.CallToolResult, error) {
	tipo := map[string]string{"2.1": "anulacion_2_1", "2.2": "anulacion_2_2"}[args.texto("subcapitulo")]
	if tipo == "" {
		return fallo("«subcapitulo» es 2.1 o 2.2"), nil
	}
	resto := argumentos{}
	for nombre, valor := range args {
		if nombre != "subcapitulo" {
			resto[nombre] = valor
		}
	}
	return conFijos(map[string]any{"tipo": tipo}, porRuta(http.MethodPost, "lroe/preparar"))(ctx, c, resto)
}

func fichaDeEnvio(ctx context.Context, c contextoMCP, args argumentos) (*mcp.CallToolResult, error) {
	obligado, err := c.obligadoDe(args)
	if err != nil {
		return fallo(err.Error()), nil
	}
	nombre := path.Base(strings.TrimSuffix(strings.TrimSpace(args.texto("carpeta")), "/"))
	if nombre == "" || nombre == "." || nombre == "/" {
		return fallo("Falta la carpeta del expediente"), nil
	}
	return resultado(c.llamar(ctx, obligado, llamada{metodo: http.MethodGet, ruta: "/archivo/lroe/envio/" + nombre}), args), nil
}

func herramientasDeModelos() []herramienta {
	periodo349 := map[string]any{"ejercicio": num("Ejercicio."), "periodo": txt("Periodo del 349: 01 a 12 o 1T a 4T.")}
	claveIVA := map[string]any{"modelo": enu("Modelo.", "303", "390"), "ejercicio": num("Ejercicio."), "periodo": enu("Periodo: 1T, 2T o 3T para el 303; ANUAL para el 390.", "1T", "2T", "3T", "ANUAL")}
	cuerpo349 := map[string]any{
		"periodo":                   libre("Periodo: ejercicio, codigo, trimestral_acreditado, bimestre_truncado y declaracion_no_presentada, como en la vista."),
		"huella_libro":              txt("La «huella_libro» de «modelo349»."),
		"huella_revision":           txt("La «huella_revision» de «modelo349»; cambia con cada guardado y con cada consulta VIES."),
		"declarante":                libre("Contacto del declarante: telefono (nueve cifras) y contacto."),
		"clasificaciones":           libre("Por id de anotación: clave_operacion (A o I en gastos; E, S, T, H o M en ingresos), pais, nif_iva, periodo_devengo {ejercicio, codigo de mes}, fuente_devengo y, en rectificativas, periodo_rectificado. Un valor nulo borra la clasificación."),
		"descartar_clasificaciones": libre("Por id de anotación con clasificación desfasada, la nota de por qué se descarta."),
		"datos_modelo":              libre("Datos que no salen del libro: sustitutiva, referencia_anterior, motivo, operaciones y rectificaciones adicionales con su fuente."),
		"revision_roi":              libre("Revisión del ROI: estado (desconocido, no_inscrito, solicitado, inscrito, baja), comprobado_el y fuente."),
	}
	return []herramienta{
		{nombre: "modelo349", titulo: "Modelo 349 de un periodo",
			descripcion: "El 349 de un periodo: las operaciones intracomunitarias candidatas que salen del libro, las clasificaciones confirmadas, la declaración calculada, las incidencias y avisos que bloquean, las comprobaciones VIES guardadas y las dos huellas que hay que reenviar al guardar. Es grande: usa «campo» (borrador.avisos, borrador.candidatos, incidencias_modelo, clasificaciones, huella_libro…).",
			parametros:  conRecorte(periodo349), requeridos: []string{"ejercicio", "periodo"}, ejecutar: porRuta(http.MethodGet, "modelos/349", "ejercicio", "periodo")},
		{nombre: "modelo349_guardar", titulo: "Guardar las decisiones del 349", escribe: true,
			descripcion: "Guarda las decisiones sobre el 349 de un periodo (clasificación de cada operación, datos del modelo, contacto, revisión del ROI) y devuelve la vista recalculada. Lee antes «modelo349» y pasa sus dos huellas. Los datos incompletos se pueden guardar; los bloqueos solo impiden generar el fichero. No presenta nada.",
			parametros:  conRecorte(cuerpo349), requeridos: []string{"periodo", "huella_libro", "huella_revision"}, ejecutar: porRuta(http.MethodPost, "modelos/349")},
		{nombre: "modelo349_comprobar_vies", titulo: "Comprobar un NIF-IVA en VIES", escribe: true,
			descripcion: "Consulta en VIES (Comisión Europea) si un NIF-IVA es válido hoy, del declarante o de un operador que figure en el periodo, y guarda la respuesta fechada como evidencia. Cambia «huella_revision»: vuelve a leer antes de guardar.",
			parametros: conRecorte(map[string]any{
				"periodo": libre("Periodo, como en la vista."), "destino": enu("A quién se comprueba.", "declarante", "operador"),
				"pais": txt("País del operador (dos letras). Solo con operador."), "nif_iva": txt("NIF-IVA del operador. Solo con operador."),
				"huella_libro": txt("La de la vista."), "huella_revision": txt("La de la vista.")}),
			requeridos: []string{"periodo", "destino", "huella_libro", "huella_revision"}, ejecutar: porRuta(http.MethodPost, "modelos/349/vies")},
		{nombre: "modelo349_pedir_descarga", titulo: "Bajar el fichero del 349", escribe: true,
			descripcion: "Entrega una dirección de un solo uso para bajar el fichero del 349 ya guardado: txt (soporte, en ISO-8859-1), json, 349 (telemático) o pdf (impreso borrador, si la plantilla está instalada). Es un borrador, no una presentación. Los argumentos tienen que reproducir exactamente lo guardado (lo que devuelve «modelo349»), con las huellas actuales; si difieren, pide guardar antes.",
			parametros:  con(cuerpo349, map[string]any{"formato": enu("Formato.", "txt", "json", "349", "pdf")}),
			requeridos:  []string{"periodo", "huella_libro", "huella_revision", "formato"}, ejecutar: pedirDescarga349},
		{nombre: "iva_preparacion", titulo: "Preparación del 303 o del 390",
			descripcion: "La preparación de un 303 (1T a 3T) o del 390: los datos que no salen del libro (actividad, código postal, régimen, IBAN, resultado, casillas manuales), los errores y avisos, si es exportable, la declaración calculada casilla a casilla y la simulación desde el libro con sus diferencias frente a lo declarado. Trae la «huella» para guardar, que es de todas las preparaciones: vuelve a leer tras cada guardado. Es grande: usa «campo» (datos, errores, avisos, simulacion.casillas, simulacion.diferencias…).",
			parametros:  conRecorte(claveIVA), requeridos: []string{"modelo", "ejercicio", "periodo"}, ejecutar: porRuta(http.MethodGet, "modelos/iva", "modelo", "ejercicio", "periodo")},
		{nombre: "iva_preparacion_guardar", titulo: "Guardar la preparación del 303 o del 390", escribe: true,
			descripcion: "Guarda los datos de preparación de un 303 o un 390 y devuelve la vista recalculada, con sus errores. Sustituye todos los datos del periodo: reenvía lo leído en «iva_preparacion» cambiando solo lo necesario. No presenta nada. Para congelar las cifras como versión y generar el fichero para la sede, sigue con «expediente_preparar_version».",
			parametros: conRecorte(con(claveIVA, map[string]any{
				"huella": txt("La «huella» de «iva_preparacion»."),
				"datos":  libre("codigo_postal, telefono, correo, actividad_tipo (1, 2 o 3), actividad_epigrafe, actividad_descripcion, fecha_alta, regimen_general_revisado, fuente, resultado (compensar o devolver), iban, sin_existencias (390) y manuales [{casilla, importe, referencia, motivo}]."),
			})),
			requeridos: []string{"modelo", "ejercicio", "periodo", "huella", "datos"}, ejecutar: porRuta(http.MethodPost, "modelos/iva")},
		{nombre: "iva_borrador_oficial", titulo: "Borrador oficial del IVA ya recogido",
			descripcion: "El estado guardado del borrador oficial de IVA de Bizkaia para un periodo y su comparación casilla a casilla con el cálculo de Kuestor. Solo lee lo guardado: solicitar o recoger un borrador en la sede es del titular en el panel.",
			parametros: conRecorte(map[string]any{"modelo": enu("Modelo.", "303", "390"), "ejercicio": txt("Ejercicio, cuatro cifras."),
				"periodo": enu("1T, 2T o 3T para el 303; AN para el 390.", "1T", "2T", "3T", "AN")}),
			requeridos: []string{"modelo", "ejercicio", "periodo"}, ejecutar: porRuta(http.MethodGet, "iva/borrador", "modelo", "ejercicio", "periodo")},
	}
}

func pedirDescarga349(ctx context.Context, c contextoMCP, args argumentos) (*mcp.CallToolResult, error) {
	obligado, err := c.obligadoDe(args)
	if err != nil {
		return fallo(err.Error()), nil
	}
	cuerpo := map[string]json.RawMessage{}
	for nombre, valor := range args {
		if nombre != "obligado" {
			cuerpo[nombre] = valor
		}
	}
	l := llamada{metodo: http.MethodPost, ruta: "/archivo/modelos/349/exportar"}
	l.cuerpo, _ = json.Marshal(cuerpo)
	if r := c.llamar(ctx, obligado, l); r.estado >= http.StatusBadRequest {
		return fallo(fmt.Sprintf("%s (%d)", strings.TrimSpace(string(r.cuerpo)), r.estado)), nil
	}
	return c.valeDeDescarga(obligado, l, "modelo-349."+args.texto("formato"))
}
