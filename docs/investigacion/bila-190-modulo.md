# BILA-02: inventario técnico del módulo oficial 190 (YW25190D v1.0.1, ejercicio 2025)

Inventario del 26/10/2026 a partir del JAR `YW25190D.jar` (SHA-256 `e74cbda3…d899`, ya fijado en `bila-retenciones-profesionales.md`), de su SQLite interno `modeloYW25190D.sqlite` y de las clases de plataforma `N4LI.jar`, `N4PL.jar` y `N4BILA.jar` (que empaqueta `N4LM.jar` y `N4MI.jar`). Las clases se descompilaron con CFR 0.152 en un directorio de trabajo fuera del repositorio; no se ha ejecutado el módulo, no se ha importado ni presentado nada y no aparece ningún dato de un obligado.

Registro usado en todo el documento:

- **Observado**: está en el bytecode descompilado, en las tablas del SQLite o en los `.properties`; se cita clase y método.
- **Deducido**: se infiere del código o de nombres de campos sin haber visto el valor en ejecución.
- **No probado**: solo se resuelve ejecutando el módulo o contrastando con la Sede.

Las fuentes descompiladas y el JAR extraído viven en un directorio de trabajo fuera del repositorio, como el resto de artefactos del laboratorio (`~/.cache/kuestor/bila-lab/`). Este documento amplía `docs/investigacion/bila-retenciones-profesionales.md` (que ya enumera los 44 campos en prosa y los bloques del 110); no repite lo que allí consta.

## 1. Estructura

### 1.1 Paquetes y clases (observado)

El JAR contiene 65 `.class`, 8 FXML, dos plantillas PDF (`YWM19025.PDF` para el 190, `YWM10T25.PDF` para el 10-T), dos bundles `messages_{es,eu}.properties` por submódulo y el propio `modeloYW25190D.sqlite`. El manifiesto solo declara `Manifest-Version: 1.0`; no hay `Main-Class`, el módulo se carga desde la plataforma por reflexión (`Modelo.getInstance(paquete)` en `ImportarFormatoOficialTask`).

| Paquete `net.bizkaia.yw25190d.…` | Clases | Qué hace |
| --- | --- | --- |
| `vista.ModeloYW25190D` | 1 | Punto de entrada. `extends net.bizkaia.bila.n4li.entidades.Modelo`. El constructor con `(CabeceraDeclaracion, DeclaracionModelo)` copia id, ejercicio, modelo, periodo y NIF de la cabecera y abre `PantallaResumenModelo190`. Expone a la plataforma `configuracionValidacionGestorImpresion`, `validaImportacionFormatoOficial`, `importarDeclaracionesFormatoOficial`, `importarDatosEjercicioAnterior` y los de recuperación Access; `migrarBD()` solo escribe un log y devuelve `true`. |
| `entidades` | 12 (`DatosAdicionalesEPSV`, `DatosPresentacionModelo`, `Dec10T`, `DeclaracionCompleta190`, `DeclaracionModelo`, `ItemTablaPercepcion` (+1 interna), `ObjParamModImpresosInfor190`, `ObjResumenPercepciones`, `ObjTempImpresoInformativo190`, `Percepcion`, `Resumen`) | POJOs. Todos los importes son `BigDecimalBila` de N4LI inicializados a cero. `Percepcion` lleva además `marcaError`, `gastosCero`, `rdtosFondos`/`rdtosFondosString` y `lineaFicFormatoOficial`. |
| `negocio` | `NegocioFactory` + 7 interfaces + 8 implementaciones (`CambioNifNegocioImp`, `ConsultasNegocioImpl`, `DatosAdicionalesEPSVNegocioImpl`, `Dec10TNegocioImpl`, `DeclaracionModeloNegocioImp`, `ImportacionFormatoOficialNegocioImpl` (+2 internas), `PercepcionNegocioImpl`, `ResumenNegocioImpl`) | Toda la lógica específica: validaciones de perceptor y declaración, totales, importación del formato oficial, generación del fichero de datos para impresión, cálculo del 10-T, importación del 110. |
| `persistencia` | `BDFactory`, `IDeclaracionBD`, `DeclaracionBDImp` | Delegación en `DeclaracionBDMod` de N4LM pasando los nombres de tabla (`MI_FORMATO_ENTRADA`, `MI_OBJETOS`, …) y las sentencias de recuperación del ejercicio anterior (`camposSelectPerceptor` adapta columnas según el ejercicio recuperado). |
| `impresion` | `ConstantesModImpModelo`, `ModuloImpresionModelo` (2.418 líneas) | Módulo de impresión del 190: `extends ModuloImpresion` (N4LM). Valida la estructura del fichero de datos (registros 0/6/1/8/2), totales y EPSV, y produce PDF, XML telemático y soporte. Se ejecuta en un proceso Java aparte (`N4MI.jar`). |
| `utils.ConstantesModelo` | 1 (653 líneas) | Nombres de BD, `CREATE TABLE` de la BD de usuario, ids de `TABLAS_MODELO`, claves de mensaje, constantes `ANIO_2007…ANIO_2025`. |
| `vista.pantalla*` | 8 pantallas × (clase + controlador) + 6 clases internas; 8 FXML | `PantallaResumenModelo190` (resumen y botones Presentar/Borrador/Resumen/EPSV/Consultas/Asistente), `PantallaDeclaracionModelo190` (lista de percepciones, Nuevo/Abrir/Eliminar/Modificar NIF/10T/exportar TXT y CSV), `PantallaPercepcionModelo190` (ficha del perceptor), `PantallaResumenRetenciones` (ingresos mensuales e «Importar ingresos modelo 110-111»), `PantallaDatosAdicionalesEPSV`, `PantallaConsultas`, `PantallaSeleccion10T` y `Pantalla10T`. |

| Paquete `net.bizkaia.yw2510td.…` (submódulo 10-T) | Clases | Qué hace |
| --- | --- | --- |
| `impresion` | `ConstantesModImpModelo`, `ModuloImpresionModelo` (590 líneas) | Módulo de impresión del certificado 10-T sobre las tablas `T10_*` y la plantilla `YWM10T25.PDF`. Valida ejercicio (`004.GRV` si está fuera de `[ejercicioFiscal-10, ejercicioFiscal]`), modelo (`005.GRV`, solo «10T»), partidas y coherencias del certificado. |
| `persistencia` | `BDFactory`, `IDeclaracionBD`, `DeclaracionBDImp` | Misma delegación en N4LM pero con `T10_MI_FORMATO_ENTRADA`, `T10_MI_OBJETOS`, `T10_MI_FORMATO_PDF`, `T10_MI_DEFIMP_*`. |
| `utils.ConstantesModelo` | 1 | `VERSION_PA = "V1.0 1-2008"`, `VERSION_MI = "V1.0 2-2008"`: el certificado no ha cambiado de versión interna desde 2008. |

### 1.2 Qué delega en la plataforma y qué es específico (observado)

Importaciones de plataforma más usadas (contadas en los 65 fuentes): `n4li.utils.CargaInicial` (26), `n4li.entidades.CabeceraDeclaracion` (24), `MensajesResourceBundle` (23), `MetodosComunes` (20), `BigDecimalBila` (19), `NegocioFactoryLI` y `ValidationError` (17), `IGestorPantallasNegocio` (15), `Declarante` (14), `Declaracion` (13), `ValidacionesGenericas` (6).

- **Genérico (N4LI)**: acceso a BD por ids de `TABLAS_MODELO` (`IGestorBDNegocio.select/insert/update/selectSum/selectCount`), carga y volcado de pantallas FXML a partir de `PANTALLAS`+`OBJETOS` (`IGestorPantallasNegocio.cargarPantalla/volcarPantalla/validacionGenerica`), gestión de errores (`IGestorErroresNegocio.anadirError/gestionaErrores`), validadores de NIF (`ValidacionesGenericas.esNifFisico/esNifJuridico/esComunidadDeBienes/esAsociacion/esOrganismoEstatalLocal/validaNombreSegunNIF…`), listas estáticas (`ListasCombosNegocio.cargarListaEstatica`), entidades `Declarante`, `PersonaContacto`, `Representante`, `Telefono`, `Email`, y el lector del formato oficial (`ValidarFormatoOficialTask`, `GestorFicherosImportacionNegocioImp`, `GestorFicherosNegocioImp`).
- **Genérico (N4LM)**: `ModuloImpresion` base, `IGestorFicherosPANegocio` (`obtenerRegistroPosiciones`, `generarPartidasFichDatosPA`), `DeclaracionBDMod`, `PDFTools`.
- **Genérico (N4PL)**: `Presentador`, `PantallaOpcionesPresentacion`, `PantallaListaCabeceraDeclaraciones`, `PantallaDeclarante`, `PantallaSeleccionModelo`.
- **Específico del 190**: mapa de datos (`MI_*` y `TBN4_*`), `PercepcionNegocioImpl.validarGenericasPantalla` y sus 30 comprobaciones, `DeclaracionModeloNegocioImp.validarDeclaracion/generarFicheroDatos`, `ResumenNegocioImpl.importar110`, `ImportacionFormatoOficialNegocioImpl.validaImportacionFormatoOficial`, `Dec10TNegocioImpl.calculos10T` y los dos módulos de impresión.

Esta división coincide con lo visto en 349/303/390: la plataforma aporta lector, pantallas, BD y errores; el módulo aporta mapa, reglas y cálculo.

### 1.3 Base de datos de usuario (observado)

`ConstantesModelo.getCreateTablasBDModeloUsuario()` crea en `modeloYW25190DUsuario.sqlite` cinco tablas: `TBN4_DECLARACION_MODELO` (NUM_PERCEP, IMP_TOTAL_PERCEP, IMP_TOTAL_RETENCIONES_INGRESOS), `TBN4_PERCEPTOR` (una fila por percepción, PK `IDENTIFICADOR_DECLARACION`+`IDENTIFICADOR_COD_PERCEPCION`, con `MARCA` de error y `MARCAGASTOS`), `TBN4_RETENCIONES` (doce meses, total, `RETENCION_SI/NO`, `MARCA_ACCESO`), `TBN4_DATOS_ADICIONALES_EPSV` y `TBN4_DECLART10` (certificados 10-T emitidos, con `DECL_T10_FEC_HOR`). **Todas las columnas de importe son `DOUBLE`** (véase 3.4).

### 1.4 El submódulo 10-T y su relación con el 190 (observado)

El 10-T es el certificado anual de retenciones que el retenedor entrega a cada perceptor. En el catálogo aparece como modelo propio (`CODIGO_MODELO=10T`, familia `190-10T`, `PAQUETE=YW25190D`, `PAQUETE_FUENTE=YW2510TD`), pero no tiene datos propios: `Dec10TNegocioImpl.calculos10T` lo **calcula a partir de las percepciones del 190** del mismo NIF (`PercepcionNegocioImpl.preparar10T`, que excluye devengos anteriores a `ejercicio-10`), por cada ejercicio de devengo presente (`cargarEjercDevengo10T`), y lo rellena con:

- `inicializarRetribucionesDinerarias` → partidas 1-12 (tres líneas: con cantidad no integrada, sin ella, y en especie) para claves A, B, C, E, M, Z y F01.
- `inicializarRetribucionesEspecie` → partidas 13-24.
- `inicializarRetribucionesExentas` → dietas L01 (25), indemnizaciones L05 (26), resto L (27); `cotizaciones` (34) = suma de `gastosSS` de todas las percepciones del ejercicio.
- `inicializarRendimientoActividadesEconomicas` → **G y F02/F03 → partidas 36/37 «actividades profesionales»** (importe = íntegra + valoración − cantidad no integrada; retención = retención practicada + ingreso a cuenta efectuado); H01-H03 → 38/39 agrícolas; I y H04/H05 → 40/41 otras.
- `inicializarPremios` → K → 42-45.
- `inicializarAtrasos` → percepciones con devengo < ejercicio, hasta dos años distintos (28-33).

La impresión (`imprimirLista`) acepta hasta **10.000 perceptores** por tirada (`PantallaSeleccion10T`, mensaje `PantallaSeleccion10T.mensajeMaximo`), valida cada certificado (`validarPantalla` de `Dec10TNegocioImpl`: retención < rendimiento a integrar, cantidad no integrada ≤ íntegro, ingresos ≤ valoración, atrasos con devengo < ejercicio, negativos prohibidos, representante obligatorio y persona física si el declarante es jurídico), genera un `BFADAT.txt` con registros `R01`, `R04`, `R05` y partidas `P00IM/P00TX/P00FE` (`T10_MI_FORMATO_ENTRADA`) y lanza el módulo de impresión del 10-T. Según el catálogo el 10-T solo permite impresos y borrador (`PERMITE_TELEMATICA=0`, `PERMITE_SOPORTE=0`).

**Deducido**: para el laboratorio el 10-T es una salida derivada del 190; no exige datos nuevos salvo el representante del declarante cuando este es persona jurídica (`Dec10TNegocioImpl.validarDeclarante`, mensajes `error.representanteObligatorio` y `error.representanteNoValido`).

## 2. Modelo de datos

### 2.1 Registros del formato de entrada (observado en `MI_FORMATO_ENTRADA`, 181 filas)

| TIPO_REG | Filas | Suma de longitudes | `IMPORTABLE` | Uso |
| --- | --- | --- | --- | --- |
| 0 | 22 | 500 | no | Presentador (colectiva) |
| 1 | 32 | 500 | **S** (en `TIPO_REG`) | Declarante |
| 2 | 44 | 500 | **S** | Percepción |
| 6 | 32 | 400 | no | Auxiliar del presentador: idioma, moneda, domicilio, firma, referencia (interno) |
| 8 | 51 | 798 | no | Auxiliar del declarante: idioma, moneda, firma, doce importes mensuales + total, `MARCA_IMPORTADA` (interno) |

Tipos de dato: `NUM` (entero sin signo), `TXT`, `IMP` (importe sin signo, 13 posiciones en el registro 2 y 15 en el total del 1), `SIM` (carácter de signo + N−1 cifras: 14 en el registro 2, 16 en `IMP_TOT_PER_IMPORTE`). **Deducido**: los importes van en céntimos sin separador, como dice el diseño oficial de soportes y sugiere el nombre `IMPORTE_CENT_CAR_SIGNO` en `MI_OBJETOS`; en generación `GestorFicherosNegocioImp.formateaValorHostPaso2De3` pone `N` en la primera posición de un `SIM` negativo y espacio si es positivo, y en lectura `rellenaDatosRegistro` sustituye un `SIM` vacío por `" 00"` y un `IMP` vacío por `"00"`. No se ha comprobado el factor 100 en ejecución.

`TRUNCABLE=S` solo en `CALLE`/`MUNICIPIO` del 0, `NIF_RET`/`NOM_RET`/`EMAIL_CON_RET`/`FILLER_1` del 1, `NOM_PER` del 2, `PUERTA`/`MUNICIPIO`/`FIRMA_LOCALIDAD` del 6 y `FIRMA_LOCALIDAD` del 8. **Observado**: la marca se aplica al **generar** (`formateaValorHostPaso2De3`: si el valor excede la longitud y es truncable se corta); en la importación el recorte de texto lo hace `GestorFicherosImportacionNegocioImp.adaptaKeysObjetoPA` por `NUMERO_CARACTERES` de `TIPOS_PRIMITIVOS` (BD de plataforma), no por `TRUNCABLE`.

### 2.2 Registro 1: declarante (observado; posiciones calculadas acumulando `LONGITUD`)

| Pos. | Campo | Long. | Tipo | Oblig. fichero | Propiedad PA |
| --- | --- | --- | --- | --- | --- |
| 1 | TIPO_REG (=1) | 1 | NUM | S | — |
| 2-4 | MODELO (=190) | 3 | NUM | S | CabeceraDeclaracion.idModelo |
| 5-8 | EJERCICIO | 4 | NUM | S | CabeceraDeclaracion.idEjercicio |
| 9-17 | NIF_RET | 9 | TXT | S | Declarante.nif |
| 18-57 | NOM_RET | 40 | TXT | | Declarante.nombreCompleto |
| 58 | SOPORTE | 1 | TXT | | (Resumen.SOPORTE_1, oculto) |
| 59-67 | TEL_CON_RET | 9 | NUM | | PersonaContacto.telefono |
| 68-107 | NOM_CON_RET | 40 | TXT | | PersonaContacto.nombreCompleto |
| 108-120 | FILLER_1 | 13 | NUM | | ceros |
| 121 | COMPLEMENTARIA | 1 | TXT | | CabeceraDeclaracion.complementaria («C») |
| 122 | SUSTITUTIVA | 1 | TXT | | CabeceraDeclaracion.sustitutiva («S») |
| 123-135 | FILLER_3 | 13 | NUM | | ceros |
| 136-144 | TOT_PER | 9 | NUM | | DeclaracionModelo.percepcion |
| 145-160 | IMP_TOT_PER_IMPORTE | 16 | SIM | | DeclaracionModelo.importeTotal |
| 161-175 | IMP_TOT_RET_ING_CUENTA | 15 | IMP | | DeclaracionModelo.importeRetencion |
| 176-225 | EMAIL_CON_RET | 50 | TXT | | PersonaContacto.correo |
| 226 | ORIGEN_FIC | 1 | TXT | | (marca estadística, oculto) |
| 227-300 | FILLER_5 | 74 | TXT | | blancos |
| 301-313 | APOR_PLAN_PSP | 13 | IMP | | DatosAdicionalesEPSV.planPSPEPSV |
| 314-326 | CONTR_PLAN_PSP_INF36 | 13 | IMP | | …planPSPInf36EPSV |
| 327-339 | CONTR_PLAN_PSP_SUP36 | 13 | IMP | | …planPSPSup36EPSV |
| 340-352 | CONTR_TOT_PLAN_PSP | 13 | IMP | | …totalPlanPSPEPSV |
| 353-365 | SALARIO_BRUTO_ENT | 13 | IMP | | …salarioBrutoPlanPSPEPSV |
| 366-369 | PORC_APOR_CONTR | 4 | IMP | | …porcAporContriSalBrutoEPSV |
| 370-373 | PORC_CONTR | 4 | IMP | | …porcContriSalBrutoEPSV |
| 374-386 | CONTR_RESTO_INF36 | 13 | IMP | | …planPSPInf36Resto |
| 387-399 | CONTR_RESTO_SUP36 | 13 | IMP | | …planPSPSup36Resto |
| 400-412 | CONTR_TOT_RESTO | 13 | IMP | | …totalPlanPSPResto |
| 413-425 | SALARIO_BRUTO_ENT_RESTO | 13 | IMP | | …salarioBrutoPlanPSPResto |
| 426-429 | PORC_CONTR_RESTO | 4 | IMP | | …porcContriSalBrutoResto |
| 430-487 | FILLER_6 | 58 | TXT | | blancos |
| 488-500 | SELLO | 13 | TXT | | referencia propia (oculto) |

Los totales (`TOT_PER`, `IMP_TOT_PER_IMPORTE`, `IMP_TOT_RET_ING_CUENTA`) y los campos EPSV llevan `TIPO_VISOR=IMPORTACION_OCULTO`: se leen pero el programa los **recalcula** tras importar (`PercepcionNegocioImpl.modificarTotalesDeclaracion`), de modo que un total mal escrito en el fichero no se detecta en la importación; sí lo detecta el módulo de impresión al presentar (3.4).

### 2.3 Registro 2: percepción (observado; 44 posiciones)

Obligatoriedad: la columna «Fich.» es `OBLIGATORIO` de `MI_FORMATO_ENTRADA` (falta → `095.GRV` «Falta Dato Obligatorio» y rechazo del registro); la columna «Pant.» es `OBLIGATORIO` de `OBJETOS` (validación genérica de pantalla, también aplicada al importar).

| Pos. | Campo | Long. | Tipo | Fich. | Pant. | Propiedad `Percepcion` |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | TIPO_REG (=2) | 1 | NUM | S | | — |
| 2-4 | MODELO (=190) | 3 | NUM | S | | (cabecera) |
| 5-8 | EJERCICIO | 4 | NUM | S | | (cabecera; se sobrescribe, ver 4.1) |
| 9-17 | NIF_RET | 9 | TXT | S | | (Declarante.nif; debe coincidir) |
| 18-26 | NIF_PER | 9 | TXT | S | S | nif |
| 27-35 | NIF_REP | 9 | TXT | | | nifRepresentante |
| 36-75 | NOM_PER | 40 | TXT | | S | nombre |
| 76-77 | COD_PRO | 2 | NUM | | S | provincia (98 = extranjero) |
| 78 | CLAVE | 1 | TXT | | S | clave |
| 79-80 | SUBCLAVE | 2 | NUM | | | subClave |
| 81-94 | IMP_PERC_INT | 14 | SIM | | | percepcionIntegra |
| 95-107 | RET_PRACT | 13 | IMP | | | retencionPracticada |
| 108-121 | VAL_PER_ESP | 14 | SIM | | | valoracion |
| 122-134 | ING_CUEN_EFECT | 13 | IMP | | | ingresoCtaEfectuado |
| 135-147 | ING_CUEN_REP | 13 | IMP | | | ingresoCtaRepercutido |
| 148-151 | EJER_DEVEN | 4 | NUM | | | ejercicioDevengo (0 = ejercicio actual) |
| 152 | CEUTA_MELILLA | 1 | NUM | | | — (sin propiedad; valor 0) |
| 153-157 | RESERVA_3 | 5 | TXT | | | — |
| 158-166 | NIF_TITULAR | 9 | TXT | | | nifTitular |
| 167 | DISCAPACIDAD | 1 | NUM | | | discapacidad |
| 168 | FILLER_4 | 1 | NUM | | | — |
| 169 | TITULAR | 1 | NUM | | | titular |
| 170 | FILLER_8 | 1 | NUM | | | — |
| 171-183 | CANT_NO_INTEG | 13 | IMP | | | cantidadNoIntegrada |
| 184-196 | GASTOS_SEG_SOC | 13 | IMP | | | gastosSS |
| 197-209 | PENSION_COMP_CONY | 13 | IMP | | | pensionConyuge |
| 210-226 | FILLER_5 | 17 | NUM | | | — |
| 227-228 | TOT_DESCEN | 2 | NUM | | | descendientes |
| 229-254 | FILLER_6 | 26 | NUM | | | — |
| 255-268 | PERC_INT_INCDAD_LAB | 14 | SIM | | | percepcionIncLaboral |
| 269-281 | RETEN_PRACT_INT_INCDAD_LAB | 13 | IMP | | | retencionIncLaboral |
| 282-295 | VAL_PER_ESP_INCDAD_LAB | 14 | SIM | | | valoracionIncLaboral |
| 296-308 | ING_CUEN_EFECT_INCDAD_LAB | 13 | IMP | | | ingresoEfectuadoIncLaboral |
| 309-321 | ING_CUEN_REP_INCDAD_LAB | 13 | IMP | | | ingresoRepercutidoIncLaboral |
| 322 | AYUDA_INFANCIA | 1 | NUM | | | ayudaInfancia |
| 323-335 | RET_ING_CTA_ESTADO | 13 | IMP | | | retIngCtaEstado |
| 336-348 | RET_ING_CTA_NAVARRA | 13 | IMP | | | retIngCtaNavarra |
| 349-361 | RET_ING_CTA_ARABA | 13 | IMP | | | retIngCtaAraba |
| 362-374 | RET_ING_CTA_GIPUZKOA | 13 | IMP | | | retIngCtaGipuzkoa |
| 375-387 | RET_ING_CTA_BIZKAIA | 13 | IMP | | | retIngCtaBizkaia |
| 388 | FILLER_23 | 1 | TXT | | | — |
| 389 | RDTOS_TRABAJO_FONDOS | 1 | TXT | | | rdtosFondosString («1» = marcado) |
| 390-394 | FILLER_22 | 5 | TXT | | | — |
| 395-500 | RESERVA_7 | 106 | TXT | | | — |

**Qué campos aplican a cada clave** (observado en `PercepcionNegocioImpl` y en `PantallaPercepcionModelo190.activarDesactivarCamposDependientesClave`; el detalle de cada regla está en el apartado 3):

| Grupo de campos | Claves en las que se admiten | Regla que lo impone |
| --- | --- | --- |
| NIF, nombre, provincia, clave | todas | `OBJETOS.OBLIGATORIO=1` |
| Subclave | obligatoria en B, F, G, H, I, L; A solo devengo 2015; C solo devengo ≥2025; E ≥2014; K >2007; prohibida en M y Z | `comprobarSubClave` |
| Percepción íntegra / valoración | todas (al menos una distinta de cero) | `comprobarImpDinerariasEspeciesIncapacidadLaboral` (`error.percepcionIntegra5`) |
| Retención practicada | todas salvo L (excepto L27 devengo 2018) | `comprobarRetencionPracticada` |
| Ingreso a cuenta efectuado / repercutido | todas salvo C, L y ciertas B según devengo | `comprobarIngresoCuentaEfectuado/Repercutido` |
| Bloque incapacidad laboral (5 campos) | solo A y B01, devengo ≥2016 (B01 ≥2021 para especie) | `comprobarImpDinerariasEspeciesIncapacidadLaboral`, `comprobarRetencionPracticadaIncLaboral` |
| Discapacidad, descendientes, pensión al cónyuge | A, B, C, M, Z | `validarDiscapacidad`, `comprobarDescendientes`, `comprobarPensionConyuge` |
| Gastos Seguridad Social y casilla «sin gastos» | A, B (no B20-B27), C, M, E01, L05, L10, L27; casilla solo A/M | `comprobarSegSocial`, `comprobarCasillaSS` |
| Cantidad no integrada | A, B, C, E, F, H, I, M, Z y **G01-G06, G08** (no G07, no L, no K) | `comprobarCantidadNoIntegrada` |
| Titular, NIF titular, ayuda infancia | solo L29 con devengo ≥2022 | `validarTitular`, `validarNIFTitular`, `validarAyudaInfancia` |
| Rdtos. gestión de fondos (pos. 389) | solo A, devengo ≥2025 | `validarRdtosTrabajoFondos`; la pantalla lo deshabilita en el resto |
| Desglose por territorio (5 campos) | **solo E con devengo ≥2023** | `comprobarRetencionIngCtaTerritoriosHistoricos`; la pantalla los deshabilita y vacía para cualquier otra clave |

Para el alcance de Kuestor: un perceptor **G** usa NIF, nombre, provincia, clave, subclave (obligatoria), íntegra y/o valoración, retención, ingresos a cuenta y devengo; puede llevar cantidad no integrada salvo en G07; no lleva discapacidad, descendientes, Seguridad Social, incapacidad, titular ni territorio. Un perceptor **A** añade gastos SS (o la casilla de ausencia de gastos), discapacidad, descendientes, pensión al cónyuge, el bloque de incapacidad laboral y la marca de rendimientos de fondos.

### 2.4 Registro 0 (colectiva) y tipos internos 6 y 8 (observado)

Registro 0 (500): TIPO_REG, MODELO, EJERCICIO, NIF_PRE (obligatorios), NOM_PRE 40, domicilio (SIGLAS 2, CALLE 20, NUMERO 5, ESCALERA 2, PISO 2, PUERTA 2, CP 5, MUNICIPIO 12, COD_PROV 2), T_RET 5 (total declarantes), T_PER_0 9 (total perceptores), SOPORTE 1, TEL_CON_PRE 9, NOM_CON_PRE 40, rellenos 64+250, SELLO 13. **No es importable** (`IMPORTABLE` vacío): un fichero con registro 0 recibe en esa línea `PantallaProgreso.importOfi.error.noImportable` = «Tipo de registro no importable.» (observado en `ValidarFormatoOficialTask.parseRegistros` y en `messages_es` de N4PL); **deducido**: el resto del fichero se procesa igualmente, porque ese error es `RECHAZO_REGISTRO` y no `RECHAZO_TOTAL_DECLARACION`.

Registros 6 (400) y 8 (798) no están en el diseño oficial: los genera `DeclaracionModeloNegocioImp.generarFicheroDatos` para el módulo de impresión (idioma `C`/`E`, moneda, firma, domicilio del presentador, los doce importes mensuales del `Resumen` y `MARCA_IMPORTADA`). `MI_VISOR_REGISTROS_TRATABLES` define la jerarquía del visor: 0 → 1 → 2 (presentador → declarante → perceptor), con el 0 exclusivo de colectivas.

### 2.5 Catálogos (observado)

- `LISTA_CLAVEPERCEPCION`: 12 claves `A, B, C, E, F, G, H, I, K, L, M, Z` (sin D ni J). `validarClave` rechaza cualquier otra con `error.contenidoIncorrecto`.
- Subclaves por ejercicio de devengo (`validarSubClave`): **devengo ≥2025 o 0 → `TBN4_SUBCLAVES`** (82 filas); 2023-2024 → `_2023_2024` (69); 2021-2022; 2020; 2019; 2018; 2016-2017; 2015; 2008-2014 → `_2014_O_ANT`; 2007; <2007 → `_2005_2006`. `cargarListasEstaticas` carga las once tablas al arrancar.
- Novedades de `TBN4_SUBCLAVES` frente a `_2023_2024`: B03 pasa a «mutualidades de funcionarios…» y aparece **B99**; aparecen **C01-C09** (antes C no tenía subclaves); **K04/K05** (premios no sujetos a retención); **L45/L46** (ayudas al alquiler y Emantzipa); desaparece L44 (COVID). Las subclaves G son las mismas: `G01` general (art. 94.1), `G02` recaudadores/mediadores/delegados de loterías, `G03` tipo reducido, `G04` art. 94.1 d), `G05/G06` propiedad intelectual general/reducido, `G07` anticipos derechos de autor, `G08` derechos de imagen.
- `TBN4_DISCAPACIDAD`: 0 sin / 1 ≥33 % y <65 % / 2 igual con ayuda de terceros / 3 ≥65 %. `TBN4_AYUDA_INFANCIA`: 1 incluye / 2 no incluye. `TBN4_TITULAR`: 1 es titular / 2 no es titular (entonces `nifTitular` obligatorio).
- `LISTA_PROVINCIAS` viene de la BD de plataforma (`DATOS_PROVINCIA`); la importación añade el código 98 «EXTRANJERO» y pone provincia 0 si el código excede la lista.

## 3. Reglas de validación y cálculos

### 3.1 Dónde se ejecutan (observado)

`PercepcionNegocioImpl.validarPantalla` → `validarGenericasPantalla`: primero la validación genérica de la plataforma (obligatorios, tipos y longitudes de `OBJETOS`/`PANTALLAS`), después 30 comprobaciones específicas en este orden: NIF y representante, nombre, clave, naturaleza del declarante, subclave (dos pasadas), discapacidad, titular, ayuda infancia, NIF titular, fondos, devengo, M/Z, importes dinerarios/especie/incapacidad, íntegra, íntegra incapacidad, valoración, valoración incapacidad, retención, ingreso efectuado, ingreso repercutido, retención incapacidad, repercutido incapacidad, efectuado incapacidad, pensión, Seguridad Social, cantidad no integrada, descendientes, casilla SS, territorios, retención obligada (K). Si hay algún error, `percepcion.setMarcaError(true)` y la fila queda marcada en `TBN4_PERCEPTOR.MARCA`. La misma rutina se usa al teclear, al importar y al presentar (`validarPercepciones`). Los textos están en `messages_es.properties` del módulo (líneas 335-529); se citan por su clave.

Convención en todas las reglas: `ejercicioDevengo == 0` se trata como el ejercicio de la declaración.

### 3.2 Por perceptor (observado, con clase y método)

**Identificación** (`validarGenericasPantalla`, `comprobarNombre`, `comprobarClave`):
- NIF del perceptor igual al del declarante → `error.nifCoincideD`.
- NIF no físico que no sea comunidad de bienes, de propietarios, asociación, sociedad civil, entidad no residente u «otros» → `error.nifCoincideR` («NIF inadecuado»); si además trae representante → `error.nifRJuridico`.
- NIF físico con representante de NIF inválido → `error.nifRCorrecto`; representante igual al perceptor → `error.nifRCoincide`.
- Nombre: `ValidacionesGenericas.validaNombreSegunNIF` exige para persona física dos apellidos y nombre (`error.nombreF`), para extranjera apellido y nombre (`error.nombreJ`); la coma se convierte en espacio antes de validar.
- Perceptor comunidad/asociación/sociedad civil/no residente/otros → solo F, G, H, I, K, L, Z (`error.claveComunidad`).
- Clave C o L29 solo si el **declarante** es organismo estatal/local (NIF P, Q, S) o asociación (G) → `error.claveEstatal4` (devengo ≥2021 o 0; variantes `claveEstatal3`/`claveEstatal` para devengos anteriores); L27 solo para organismo estatal u «otros» (V) → `error.claveEstatal2`.

**Clave y subclave** (`validarClave`, `validarSubClave`, `comprobarSubClave`):
- Clave fuera de la lista o subclave inexistente para esa clave en la tabla del devengo → `error.contenidoIncorrecto`.
- Subclave vacía cuando es obligatoria (B, F, G, H, I, L; A si devengo 2015; C si ≥2025; E si ≥2014; K si >2007) → `error.campoObligatorio` + «Subclave».
- Para devengos **anteriores** al ejercicio se aplican los juegos históricos (`error.ejercicioClave*`): G admite 01-04 hasta 2015, 01-03 de 2016 a 2022, libre desde 2023; K 01 hasta 2014, 01/03 hasta 2024, 01/03/04/05 desde 2025; B 01/03/10-14/20-27/99 desde 2025; C sin subclave hasta 2024 y 01-09 desde 2025.
- Devengo fuera de `[ejercicio-10, ejercicio]` → `error.ejercicioDevengo`; M con devengo 2009 → `error.ejercicioM`; **Z fuera de devengo 2020-2024 → `error.ejercicioZ`**, por lo que Z no puede usarse con devengo 2025 ni 0.

**Importes** (`comprobarImpDinerariasEspeciesIncapacidadLaboral`, `comprobarImportePercepcionIntegra`, `comprobarValoracion`):
- Todos los importes se rechazan si superan ±10.000.000.000,00 (`error.contenidoExcesivo`).
- Íntegra, valoración y sus homólogos de incapacidad todos cero → `error.percepcionIntegra5` («debe consignar importe íntegro y/o valoración»).
- Negativos solo si el devengo es distinto del ejercicio (`error.percepcionIntegra6` / `error.valoracion6`); no se pueden mezclar signos entre los cuatro importes (`error.percepcionIntegra7`); valoración >0 con íntegra <0 → `error.valoracion5` y viceversa `error.percepcionIntegra4`.
- Topes L12 30.050,61 y L15 60.101,21 (`error.percepcionIntegra2/3`, `error.valoracion2/3`).
- Valoración en especie debe ser cero en C, B01, L04/06/07/13/24/27/28/29/35/36/42-46 y en B10-B14 con devengo >2015 (`error.valoracion4`).
- Bloque de incapacidad laboral: solo A y B01 (`error.retencionIncLaboral1` / `error.valoracionIncLaboral3`), devengo ≥2016 (`…2`), y B01 solo desde 2021 para especie/ingresos (`error.ingCtaRepIncLaboral3`).

**Retención e ingresos a cuenta** (`comprobarRetencionPracticada`, `comprobarRetencionPracticadaIncLaboral`, `comprobarIngresoCuentaEfectuado`, `comprobarIngresoCuentaRepercutido`, `comprobarRetencionIngCtaObligado`):
- Retención ≠0 en clave L (salvo L27 con devengo 2018) → `error.retencion1`.
- **Retención ≥ percepción íntegra → `error.retencion2`** («debe ser menor»): la comparación es `esMayorIgual`, así que retención igual a la íntegra también falla, y una retención con íntegra cero (solo especie) también.
- Retención de incapacidad ≥ íntegra de incapacidad → `error.retencionIncLaboral3`.
- Ingreso a cuenta efectuado ≥ valoración → `error.ingreso2` (también estricto); repercutido > efectuado → `error.ingreso3`.
- Ingresos a cuenta deben ser cero en C, L y ciertas B por devengo → `error.ingreso1`. **Observado**: la condición para B01 está escrita `clave.equals("B") && clave.equals("01")` (compara la clave consigo misma), de modo que B01 **no** queda bloqueada por esta regla, aunque el mensaje la cite.
- K01/K03 con devengo ≥2025 exigen retención o ingreso a cuenta (`error.retIngCtaClaveK01K03`); K04/K05 exigen cero (`error.retIngCtaClaveK04K05`).

**Desglose por territorio** (`comprobarRetencionIngCtaTerritoriosHistoricos`): solo clave **E** con devengo ≥2023. Si hay retención o ingreso a cuenta, la suma Estado+Navarra+Araba+Gipuzkoa+Bizkaia debe ser igual a retención+ingreso efectuado (`error.retIngCtaTH2`) y no puede estar vacía (`error.retIngCtaTH4`); E con devengo <2023 → `error.retIngCtaTH1`; cualquier otra clave con algún territorio informado → `error.retIngCtaTH3` («Debe ser cero»). La pantalla deshabilita y vacía los cinco campos salvo para E. Para A y G no existe desglose.

**Gastos y deducciones** (`comprobarSegSocial`, `comprobarCasillaSS`, `comprobarCantidadNoIntegrada`, `comprobarPensionConyuge`, `comprobarDescendientes`, `validarDiscapacidad`):
- Gastos SS solo en A, B, C, M, E01, L05, L10, L27 (`error.seguridad1`), nunca en B20-B27 (`error.seguridad4`); tope = íntegra + valoración + ingreso efectuado − repercutido + los cuatro de incapacidad (`error.seguridad2`); si ese tope ≤0 no se admiten gastos (`error.seguridad3`).
- **Clave A (o M) con íntegra ≠0, gastos SS = 0 y devengo igual al ejercicio exige marcar la casilla «sin gastos»** (`error.casilla3`); la casilla solo es válida en A/M (`error.casilla1`) y con gastos cero (`error.casilla2`). Al importar, `validarPercepcionesFicFormatoOficial` la marca automáticamente.
- Cantidad no integrada: prohibida en L (`error.cantidad1`); solo A, B, C, E, F, G01-G06, G08, H, I, M, Z (`error.cantidad2`); en A/B/C/M/Z/E/F01 no se admite con íntegra y valoración a la vez (`error.cantidad3`); tope **75 %** de (íntegra+valoración, con incapacidad) o **65 %** en M (`error.cantidad4/5`); además retención + cantidad no integrada ≤ íntegra (`error.cantidad6`), ingreso efectuado + cantidad ≤ valoración (`error.cantidad7`), o la suma de ambos (`error.cantidad10`).
- Pensión compensatoria, descendientes (máx. 40) y discapacidad solo en A, B, C, M, Z (`error.pension`, `error.descendientes1/2`, `error.cantidad2` reutilizado para discapacidad).
- Titular/NIF titular/ayuda infancia solo L29 con devengo ≥2022, y obligatorios en ese caso (`error.titular2/3`, `error.nifTitular2`, `error.nifTitularVacio`, `error.ayudaInfancia2/3`); el NIF del titular debe ser físico y distinto del perceptor.
- Marca de rendimientos de fondos solo A y con íntegra o valoración distintas de cero (`error.rdtosFondosClaveA`, `error.rdtosFondos2`).

### 3.3 Por declaración en el programa de ayuda (observado)

`DeclaracionModeloNegocioImp.validarDeclaracion(declaracion, tipoPresentacion, colectiva)` agrega:
- `validarPantalla`: validación genérica de `DeclaracionModelo` (tipos `NUMERICO9`, `IMPORTE13`).
- `validarDeclarante`: reglas de la pantalla de declarante de la plataforma (`PANTALLADECLARANTE`).
- `validarPercepciones`: sin percepciones → `error.perceptorVacio`; vuelve a validar cada una, añade `error.enPerceptor <NIF>` por cada errónea y actualiza `MARCA` en masa (`actualizarMarcaErronea`).
- `validarMarcaAcceso`: **exige que existan filas con `MARCA_ACCESO=1` en `TBN4_RETENCIONES` y en `TBN4_DATOS_ADICIONALES_EPSV`**, es decir, que el usuario haya entrado y aceptado las pantallas «Resumen retenciones e ingresos a cuenta» y «Aportaciones/contribuciones a Planes de Empleo» (`error.marcaAcceso`, `error.marcaAccesoEPSV`). **Observado**: `grabarDeclaracion` (usado tanto al crear a mano como al importar) inserta ambas filas con `marcaAcceso="0"`, y solo `PantallaResumenRetenciones` (línea 155) y `PantallaDatosAdicionalesEPSV` (línea 183) la ponen a `"1"` al aceptar; la importación por fichero llama después a `modificarDatosAdicionalesPlanPSP`, que no toca la marca en lo leído. **Deducido**: presentar tras importar exige abrir y aceptar las dos pantallas.
- `validarImporteTotal`: totales ≤ 9.999.999.999.999,99 (`error.importeTotal`, `error.importeTotalRetencion`).
- `validarAccionDeclaracion`: persona de contacto definida (misma, otra o la del presentador) con teléfono y nombre (`error.personaContacto*`).

**Totales** (`PercepcionNegocioImpl.modificarTotalesDeclaracion`, llamado tras cada alta, modificación, borrado e importación): `NUM_PERCEP` = `COUNT(*)` de `TBN4_PERCEPTOR`; `IMP_TOTAL_PERCEP` = Σ(IMPORTE_PERC_INT + VAL_PERC_ESP + PERC_INT_INCDAD_LAB + VAL_PERC_ESP_INCDAD_LAB); `IMP_TOTAL_RETENCIONES_INGRESOS` = Σ(RETEN_PRACT + ING_CUEN_EFEC + RETEN_PRACT_INT_INCDAD_LAB + ING_CUEN_EFEC_INCDAD_LAB). **Observado**: cada sumatorio llega como `Double` de `selectSum` y se convierte con `new BigDecimal(Double, MathContext.DECIMAL64)`; las columnas son `DOUBLE`. **Deducido**: existe riesgo de redondeo binario en totales con muchos perceptores; es un punto de contraste directo con la regla `NUMERIC` de Kuestor y solo se mide ejecutando.

**Resumen de ingresos** (`ResumenNegocioImpl.calculosPantalla`, `comprobarCampoIngreso`): `total` = suma de los doce meses; `ingreso` = «1» si cero, «2» si >0; total >0 obliga a marcar «Sí ha ingresado» (`error.ResumenIngresoSi`), total 0 con «Sí» → `error.ResumenIngresoNo`, total 0 sin marcar «No» → `error.ResumenIngresoVacio`; cada importe ≤ 99.999.999.999,99 (`error.ResumenTotal`).

**Cuadre con el 110** («Importar ingresos modelo 110-111», `ResumenNegocioImpl.importar110`): lee de la **BD local de la plataforma** (`TBN4_CABECERA_DECLARACION`) las cabeceras de modelo 110 u 111 del mismo NIF y ejercicio, y toma `RESULTADO_DECLARACION` por `IDENTIFICADOR_PERIODO_DECL` y `IDENTIFICADOR_TIPO_DECLARACION` (1 normal, 2 complementaria); solo para ejercicio 2016 consulta además el Access legado `YT15OS` vía `C:\windows\BFA.ini`. `PantallaResumenRetenciones.importarDatos110` vuelca esos importes al mes/trimestre correspondiente y avisa `noHayDatosImportar` si no hay nada. Es decir: **no consulta la Sede ni justificantes**, solo los 110 preparados en la misma instalación de BILA, y no se ha encontrado en el programa de ayuda ninguna comprobación de que `Resumen.total` coincida con `IMP_TOTAL_RETENCIONES_INGRESOS` (ausencia observada en PA; en el módulo de impresión tampoco, ver 3.4; no se descarta que exista en N4MI, que no se ha descompilado).

**EPSV** (`DatosAdicionalesEPSVNegocioImpl`): si se marca «Sí», alguna cifra obligatoria (`error.obligatorioUno`); con «No», ninguna (`error.DatosAdicionalesIngresoSi`); total de contribuciones = <36 + ≥36 (`error.importes`); salario bruto > aportaciones + contribuciones (`error.SalarioBrutoAportaciones`, `error.contenidoIncorrecto`); los porcentajes se calculan en `calculosPantalla`.

### 3.4 Por declaración en el módulo de impresión (observado en `impresion.ModuloImpresionModelo`)

Al presentar (`DeclaracionModeloNegocioImp.presentarDeclaracion`) se genera `BFADAT.txt`, se escribe un fichero de parámetros y se lanza `N4MI.jar` como proceso externo; el resultado se lee de `BFAERR.txt` (cualquier línea con «GRV» es fallo) y se comprueba que exista el PDF. El módulo de impresión del 190 (`validarObjDeclaracion`, `validaRegistroYEstructura*`) comprueba:
- Ejercicio del registro 0/1 contenido en `infoPaquete.getejercicios()` → `834.GRV` «Ejercicio Erróneo» (en borrador no se exige para el presentador).
- Colectiva: presentador presente (`1001.GRV`), mismo ejercicio en todos los declarantes para telemática (`865.GRV`), NIF de declarante repetido (`994.GRV`), registro auxiliar 8 presente (`804.GRV`), al menos un perceptor por declarante (`806.GRV`), colectiva sin declaraciones (`812.GRV`).
- **Cuadres**: `IMP_TOT_PER_IMPORTE` = Σ íntegra+valoración+incapacidad (`840.GRV`), `IMP_TOT_RET_ING_CUENTA` = Σ retención+ingreso efectuado+incapacidad (`842.GRV`), `TOT_PER` = número de registros 2 (`801.GRV`), totales EPSV (`843/844.GRV`), salario bruto > aportaciones+contribuciones (`848-851.GRV`).
- Otros códigos del bundle del módulo: `105.GRV` (más de 100 declarantes por envío telemático; el catálogo fija `PRESENTACION_FICHERO_MAX=70` desde la 1.1.0 de YW21190D), `852/853.GRV` (más de 50.000 registros por Internet), `818.GRV` clave errónea, `829.GRV` provincia del perceptor, `835/836.GRV` signo, `837-839.GRV` complementaria/sustitutiva, `924.GRV` L44 fuera de 2020-2024.

Los textos `0xx.GRV`-`9xx.GRV` del 190 viven en el `messages_es.properties` del propio módulo; los genéricos (`050`, `095`, `102`, `125`, `903`, `908`) en el de N4LM.

## 4. Formatos

### 4.1 Importación del formato oficial (observado; `ValidarFormatoOficialTask` de N4LI + `ImportacionFormatoOficialNegocioImpl`)

Flujo:
1. `MetodosComunes.leeFichero(ruta, ConstantesLib.DEFAULT_ENCODING)` con **ISO-8859-1** (`ConstantesLib.java:1401`; `ConstantesModImp.DEFAULT_ENCODING` es la misma codificación para la generación). Si el fichero tiene una sola línea se trocea cada 500 caracteres (`recuperarLongitudRegistro` = suma de longitudes del registro 1).
2. Por línea: se identifica el tipo por la primera posición; si no es importable (`IMPORTABLE=S` solo en 1 y 2) → `RECHAZO_REGISTRO` «Tipo de registro no importable.»; si lo es, `GestorFicherosNegocioImp.rellenaDatosRegistro` rellena la línea con espacios hasta 500 (una línea más larga no se recorta aquí; **deducido**: el exceso queda en `RESERVA_7`/`SELLO` y se ignora), corta por posiciones, hace `rtrim`, sustituye vacíos no obligatorios por `0`/`00`/`" 00"` y limpia caracteres no numéricos en NUM/IMP/SIM; falta de obligatorio → `095.GRV`.
3. `configuracionValidacionGestorImpresion` del módulo declara `RECHAZO_TOTAL_DECLARACION` para el registro 1 y `RECHAZO_REGISTRO` para el 2. **Deducido** (de `validaTipoError`, que busca en el mapa de datos una clave llamada «1» o «2» que nunca existe): cualquier error de formato en un registro 1 rechaza esa declaración completa y las líneas que la siguen hasta el próximo 1; un error en un 2 rechaza solo esa línea.
4. `adaptaKeysObjetoPA` traduce `Objeto.Propiedad` del mapa a `ObjetoPA.PropiedadPA` y **recorta los TXT a `NUMERO_CARACTERES` de `TIPOS_PRIMITIVOS`** (BD de plataforma).
5. `validaImportacionFormatoOficial` (módulo): por cada registro 1 crea `Declarante` (`descomponerNombreApellidosAObjeto`: 3 palabras → apellido1, apellido2, nombre; 2 → apellido1, nombre; 1 o más de 3 → todo al nombre; si el NIF es jurídico, `comprobarNifJuridico` lo recompone en un único nombre), `PersonaContacto` (teléfono, nombre, correo), `DatosAdicionalesEPSV` y la cabecera: `idPeriodo="0A"`, `marcaImportada="S"`, **`idEjercicio` = el ejercicio seleccionado en la pantalla, no el del fichero** (líneas 288-290, 354-358 y 428-432: el valor leído se sustituye por `ejercicioSel`), complementaria solo si «C», sustitutiva solo si «S»; si vienen las dos marcas, o las dos posiciones traen un valor distinto de «C»/«S»/blanco, se consigna como normal con `aviso.declaracionConsignadaComoNormal`; un valor extraño en una sola de ellas se ignora en silencio. El flag `rechazoFicheroEjercicio` que dispararía `error.EjercicioIncorrecto` nunca se pone a `true` en el código descompilado (CFR avisa de que no pudo estructurar del todo el método; **deducido**: ese mensaje es inalcanzable en esta versión).
6. Por cada registro 2: se construye `Percepcion` por reflexión (`setPropiedadObjeto`: `int` → `parseInt`, `BigDecimalBila` → `new BigDecimalBila(valor)`, resto `String`), `rdtosFondosString="1"` → `rdtosFondos=true`, provincia 98 → «EXTRANJERO», provincia fuera de la lista → 0. Se rechaza el registro si el NIF del perceptor es el del declarante (`error.nifCoincideD`) o si su `NIF_RET` no coincide con el declarante en curso o está vacío (`error.nifDeclaranteDistinto` «…son ignorados»); un 2 sin 1 previo → `error.declaranteInexistenteOper`.
7. `validarDeclaracion` (módulo): valida el declarante nuevo con las reglas `IMPORTACION_FORMATO_OFICIAL` (si la persona de contacto se llama igual que el declarante físico, pasa a «misma persona» con teléfono y correo), fija familia `190-10T`, valida la cabecera, y en `validarPercepcionesFicFormatoOficial` pone `gastosCero=true` en A/M con gastos SS 0 y devengo actual, vacía la subclave de A si el devengo no es 2015 y ejecuta `validarPantalla` sobre cada percepción. Los errores se **listan** con «Error en el registro: N - Percepción: NIF: texto» pero la percepción **se importa igualmente** con `MARCA=1` (observado: `listaPercepcionesActualizada.add(percepcion)` antes de comprobar errores; la marca impide presentar hasta corregirla, por `validarPercepciones`).
8. `importarDeclaracionesFormatoOficial`: da de alta el declarante si no existe (con `marcaErronea="S"` si no valida), graba la cabecera, inserta las percepciones en transacciones de 1.000 (`ImportarFormatoOficialNegocio.insertarMultiplesRegEnUnaTransaccion`, solo si la BD es «red libre»), recalcula totales y graba EPSV. El informe final lo escribe la plataforma (`grabaRechazadosAvisosAfich`: procesados/aceptados/rechazados).

Qué es genérico y qué propio: lectura, troceo, identificación de tipo, rellenos, truncado por tipo primitivo, política de rechazo, transacciones y pantalla de progreso son de N4LI/N4PL (idénticos a los del 349); el mapa de 500 posiciones, el montaje de objetos, las sustituciones de ejercicio/periodo y las validaciones son del módulo.

### 4.2 Fichero de datos, XML telemático, PDF y soporte (observado)

- **BFADAT.txt** (`generarFicheroDatos`): por declarante, registro 1 + registro 8 + un registro 2 por percepción, generados por `obtenerRegistroPosiciones` desde `MI_FORMATO_ENTRADA` (ahí actúa `TRUNCABLE`); si hay más de un declarante, registro 0 + registro 6 al principio con `totalDeclarantes` y `totalPerceptores`. Escrito en ISO-8859-1. `rdtosFondos` se vuelca como «1»/«0»; complementaria como «C», sustitutiva como «S», `marcaImportada` «S» o vacío.
- **XML telemático** (`MI_FORMATO_XML`, 80 filas): registros `R0` (PROC=H, EJER, MOD=190, PERIODO=0, fecha/hora de creación, ORIGEN, versión), `RC` (hash y datos de recepción, valores «V» que rellena la plataforma), `RI` y `RP` (datos del declarante, NIFD/NOMD/contacto/correo, complementaria/sustitutiva, `NUM001` total perceptores, `PART002` total percepciones, `PART003` total retenciones, `NUMRET`/`NUMPER`, `PARTENE…PARTDIC` y `PART004` del resumen de ingresos, sello, idioma, tipo de presentación, cuenta bancaria y forma de pago, y los campos `*_BIZKAIBAI` de la respuesta). **No hay nivel de perceptor en el XML**: los perceptores viajan en el fichero de 500 posiciones que produce N4MI (**deducido** de que `MI_FORMATO_XML` carece de registro de detalle y de que la familia tiene `PERMITE_SOPORTE=1`). No se ha descompilado N4MI; el envase final es «no probado».
- **PDF** (`MI_DEFIMP_*`, `MI_FORMATO_PDF` 151 filas en `S01` 18 / `S02` 36 / `S06` 33 / `S08` 64): plantilla única `YWM19025.PDF`; páginas `19001` Datos del retenedor, `19003` Etiqueta, `19006` Presentación telemática, `19011` Datos del presentador, `19021` Datos de la declaración (carátula de Internet, `NOIMPRIMIBLE`). Documentos: `PAPEL_IMPRESO_DECLAR` (19001), `PAPEL_IMPRESO_PRESEN` (19011), `NET_IMPRESO` (19021), `NET_INS_IND`/`NET_INS_COL` (19006), `SOPORTE` (19003), `HOJA_PDF`. `S02` reproduce los 36 campos con contenido del registro 2 (sin rellenos) con tipos `SIM`/`NNE+`; el borrador añade `_ZIRRIBORROA` al nombre del PDF. No hay ninguna página por perceptor: el impreso es una hoja resumen más etiquetas.
- **Soporte**: `PERMITE_SOPORTE=1` en el catálogo, documento `SOPORTE` → etiqueta 19003, mensajes `300-308` y `852/853.GRV` (más de 50.000 registros obligan a soporte); `PRESENTACION_REGISTROS_MAX=50000`, `PRESENTACION_FICHERO_MAX=70`, `PRESENTACION_IMPRESO_MAX=999999`.
- **Exportación de la lista**: `PantallaDeclaracionModelo190` tiene «exportar a TXT» y «exportar a CSV» (`handleExportarATxt/ACsv`); su formato no se ha revisado.
- **Recuperación del ejercicio anterior** (`importarDatosEjercicioAnterior`, `DeclaracionBDImp.recuperarDatosEjercicioAnterior`, `TABLA_PREGUNTAS` con tres opciones): copia declarante, percepciones (con o sin importes a cero) y resumen de la BD de usuario del paquete anterior; `camposSelectPerceptor` adapta columnas por ejercicio. Fuera del alcance de Kuestor, pero explica `IMPORTABLE_EJER_ANTERIOR=1`.

## 5. Ejercicios

- **Catálogo (observado, `InstalacionModelos.sqlite`)**: filas `190` y `10T` para cada ejercicio 2015-2025, familia `190-10T`, `CODIGO_PERIODOS=A`; `190/2025` → `PAQUETE=YW25190D`, `EJERCICIO_PRESENTACION=2026`, `IMPORTABLE_FORMATO_OFICIAL=1`, `IMPORTABLE_EJER_ANTERIOR=1`, colectiva/complementaria/sustitutiva/impresos/telemática/soporte/envío directo/borrador/varias declaraciones/duplicable = 1. **No hay fila para 2026**. `IMPORTACION_FORMATO_OFICIAL` solo tiene `190/2014` (**deducido**: tabla heredada de la primera versión importable; `MODELO.IMPORTABLE_FORMATO_OFICIAL` es la que gobierna, según `ConstantesLib.SELECT_MODELOS_IMPORTACION_FORMATO_OFICIAL`). `PAQUETE`: versión 1.0.1 del 16/12/2025, `VERSION_PLATAFORMA_REQUERIDA=1.1.55`, `OBLIGATORIA_ACTUALIZACION=1`, cambios «Adaptación al ejercicio 2025. Cambio Normativa».
- **Código (observado)**: `ConstantesModelo` define `ANIO_2007…ANIO_2025` y `ANIO=2016`, pero ninguna otra clase las usa; las únicas comparaciones de ejercicio de cabecera son `== 2016` (Access del 110) y `cabecera.getIdEjercicio() == dec10t.getEjercicio()` (10-T). Las reglas de perceptor comparan el **devengo** con literales (`>= 2025`, `<= 2024`, …) y con `cabecera.getEjercicio()` (ventana de 10 años).
- **Qué limita realmente el ejercicio**: (a) el catálogo, que solo asocia YW25190D a 190/2025; (b) el módulo de impresión, que exige que el ejercicio del registro 0/1 esté en `infoPaquete.getejercicios()` (`834.GRV`); (c) la importación, que ignora el ejercicio del fichero y pone el seleccionado. **Deducido**: si Bizkaia publicara una fila 190/2026 apuntando al mismo paquete (como hizo con YW21190D para 2021 y 2022), el código aceptaría devengo 2026 sin cambios, porque todos los umbrales de 2025 son `>=`; sin esa fila el módulo está limitado a 2025. **No probado**: qué ejercicios ofrece la pantalla de selección y qué devuelve `getejercicios()` en una instalación real.

## 6. Incógnitas que solo se resuelven ejecutando, y primer caso sintético

### 6.1 Incógnitas (no probado)

1. Factor de los importes del fichero (céntimos sin separador) y tratamiento real del signo en `SIM` al importar y al generar.
2. Redondeo de los totales calculados vía `selectSum` (`Double` → `BigDecimal`), sobre todo con importes con céntimos y muchos perceptores; comparar `IMP_TOTAL_PERCEP` con la suma exacta.
3. Confirmar que tras importar por fichero hay que abrir y aceptar las pantallas de Resumen y EPSV para que `validarMarcaAcceso` deje presentar (el código lo indica), y si «Importar ingresos 110-111» exige haber preparado los 110 en la misma instalación.
4. Qué hace la plataforma con un fichero con registro 0 (aviso y sigue, o rechazo), con líneas de menos de 500 caracteres (relleno) y de más (ignora el exceso), y con CRLF/LF.
5. Si `error.EjercicioIncorrecto` es alcanzable por otra vía y qué ocurre cuando el fichero trae ejercicio 2024 y se selecciona 2025 (según el código, se importa como 2025 sin aviso).
6. Comportamiento con retención exactamente igual a la íntegra (el código la rechaza) y con percepciones G solo en especie (retención obligatoriamente cero por `error.retencion2`).
7. Contenido exacto del fichero telemático final (N4MI) y del PDF generado; si Sede acepta el mismo fichero de 500 posiciones.
8. Si el 10-T de un perceptor G imprime correctamente las partidas 36/37 y qué pide cuando el declarante es persona jurídica sin representante dado de alta.
9. Qué ejercicios ofrece la pantalla de selección de modelo y si el 10-T aparece como modelo seleccionable o solo desde el botón «10T» de la lista.

### 6.2 Primer caso sintético propuesto

Un declarante persona jurídica (NIF ficticio con letra de control válida, nombre de una sola cadena para evitar el troceo de apellidos y porque `claveComunidad` no se aplica al declarante), ejercicio 2025, persona de contacto con nombre, teléfono y correo, y tres percepciones con devengo 2025 (o vacío):

| # | Clave/subclave | Perceptor | Íntegra | Retención | Otros campos |
| --- | --- | --- | --- | --- | --- |
| 1 | A (sin subclave) | persona física «AP1 AP2 NOMBRE», provincia 48 | 24.000,00 | 3.600,00 | gastos SS 1.500,00 (o casilla «sin gastos» marcada y 0), discapacidad 0, descendientes 0 |
| 2 | G01 | persona física «AP1 AP2 NOMBRE», provincia 48 | 10.000,00 | 1.500,00 | ingresos a cuenta 0, sin cantidad no integrada |
| 3 | G03 | la misma persona o distinta, provincia 48 | 2.000,00 | 140,00 | ídem |

Dos recorridos sobre el mismo caso:

- **Importado por fichero oficial**: un `.txt` ISO-8859-1 con un registro 1 (totales y EPSV a cero, para comprobar que se recalculan) y tres registros 2, sin registro 0, en líneas de 500 caracteres terminadas en CRLF; una segunda variante con ejercicio 2024 en el fichero para confirmar la sustitución por el seleccionado; una tercera con un registro 2 cuyo `NIF_RET` no coincide, para ver `error.nifDeclaranteDistinto`. Registrar el informe de procesados/aceptados/rechazados, los totales en `TBN4_DECLARACION_MODELO`, la `MARCA` de cada perceptor y si `gastosCero` queda marcado en el A.
- **Tecleado**: dar de alta las mismas tres percepciones en `PantallaPercepcionModelo190`, anotando qué campos deshabilita la pantalla en A y en G, el error que aparece si se omite la subclave en G o la casilla de gastos en A, y el aviso con retención igual a la íntegra. Abrir Resumen de retenciones (sin importar 110, totales 0 y «No ha ingresado» para que valide; luego con 5.240,00 repartidos por trimestres y «Sí») y EPSV («No»), generar borrador, leer `BFADAT.txt` y `BFAERR.txt`, y comparar los dos registros 2 generados con los del fichero importado byte a byte.

Al terminar ambos recorridos se tendrá el contrato real de los 44 campos para A y G, el comportamiento del redondeo y la lista de pantallas que hay que tocar antes de presentar; con eso se puede escribir la primera prueba de contraste del paquete 190 de Kuestor sin adoptar ninguna regla del módulo como norma fiscal.
