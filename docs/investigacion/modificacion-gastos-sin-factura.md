# Modificación de gastos sin factura del LROE 140, subcapítulo 2.2

Consulta de fuentes oficiales de Batuz, 25/10/2026. El [índice técnico](https://www.batuz.eus/es/documentacion-tecnica) publica el paquete XSD y las especificaciones de 12/08/2026.

## Operación y contenido

El alta `A00` y la modificación `M00` comparten el esquema de petición. Una modificación envía un registro completo `Gasto`, no un parche de campos aislados. En 2.2 la identidad de la anotación es fecha de operación, epígrafe, concepto y línea. El importe de gasto IRPF está en `Renta/ImporteGastoIRPF`. Fuentes: [especificaciones de envío masivo v1.0.10, §6.1.2.1](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_especificaciones_envio_masivo_v1_0_10.pdf); [XSD oficiales](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_esquemas_xsd.7z), `LROE_PF_140_2_2_Gastos_Sinfactura_AltaModifPeticion_V1_0_2.xsd` y `batuz_TiposComplejos.xsd` (`GastoSinFacturaType`, `RentaGastosLineaType`, `IDGastoSinFacturaType`).

Además de esos campos, el registro admite `ContraparteDeclaradaProveedora`, `IDFacturaPeriodificar`, y, dentro de `Renta`, `TerritorioAltaActividad`, `NumeroFijoOReferenciaCatastral`, `ReferenciaBien` y `CriterioCobrosYPagos`. Todos son opcionales en el XSD; cuando figuran en la anotación consultada, una modificación de importe debe conservarlos para no alterarlos por omisión. Esta última exigencia es un criterio de integridad del producto derivado del carácter de registro completo de M00, no una regla fiscal adicional. Fuente: [XSD oficiales](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_esquemas_xsd.7z), `batuz_TiposComplejos.xsd`.

La modificación exige una anotación preexistente; una petición con duplicados se rechaza. Para 2.2, el importe IRPF debe ser distinto de cero y puede ser negativo. Fuentes: [validaciones y errores v1.0.13, §§3.2.1 y 3.2.3.2](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_validaciones_errores_v1_0_13.pdf).

## Evidencia y alcance de la prueba

El acuse HTTP informa un estado global y, si se admite la presentación, el XML informa el resultado de cada registro. La consulta posterior expone el estado de la anotación, su fecha de presentación del alta y la fecha del último cambio. Fuente: [especificaciones v1.0.10, §§6.2.1–6.2.2](https://www.batuz.eus/fitxategiak/batuz/lroe/batuz_lroe_especificaciones_envio_masivo_v1_0_10.pdf).

El contrato automatizado crea una única cuota sintética en el sandbox, consulta la clave, prepara M00 desde esa consulta, cambia solo el importe IRPF de 371,51 € a 371,52 €, exige acuse correcto y consulta posterior con **una sola anotación** de la misma clave e importe nuevo. Sincroniza e importa dos veces para acreditar actualización sin duplicado, comprueba que el gasto 2.2 no aporta IVA al 303 calculado solo con esta anotación y compara la petición y el acuse originales del alta antes y después. Los importes son de prueba; ni la aceptación XML ni el 303 recompuesto prueban una liquidación fiscal completa. La presentación se limita al entorno oficial de pruebas.

Ejecución del 25/10/2026: `TestContratoRemotoModificacion22` pasó en 5,84 s contra el sandbox oficial. Alta y M00 devolvieron `Correcto` global y por registro. La verificación del expediente M00 no encontró discrepancias, la consulta e importación posteriores mantuvieron una sola anotación con 371,52 € de gasto IRPF, y la casilla 30 calculada solo con esa anotación quedó en 0,00 €. La petición y el acuse originales del alta siguieron idénticos. La anotación sintética permanece en el sandbox para auditar el caso. Evidencia privada: `tmp/lroe-oficial/lroe-ciclo-485003328/` y log `tmp/lroe-oficial/modificacion22-20261025.log`. No se llamó a producción.
