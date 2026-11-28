# Casos de la vertical LROE

Los manifiestos separan los datos publicados de los creados para el escenario. Los XML de gasto son peticiones sintéticas; el XML de ingresos 1.1 es una respuesta oficial copiada sin cambios. Ninguno prueba una liquidación fiscal.

- `material-oficina-2.1`: [KA-01716](https://dfb.microsoftcrmportals.com/es-ES/Articulo/?Code=KA-01716). Base 1.000, IVA soportado 210 y total 1.210 €.
- `cuota-autonomos-2.2`: [manual LROE 140, caso 9](https://www.batuz.eus/fitxategiak/batuz/lroe/lroe_140_v_1_0.pdf). Gasto sin factura de 371,51 €; fecha y epígrafe adaptados.
- `mobiliario-3.1-2.1`: [KA-01732](https://dfb.microsoftcrmportals.com/es-ES/Articulo/?Code=KA-01732). Alta de bien antes de su factura, base 3.000 € más IVA del 21 %. La amortización publicada no se usa como expectativa de la suite por la discrepancia de redondeo recogida en `docs/investigacion/lroe-suite-vertical.md`.

- `ingresos-1.1-consulta`: respuesta oficial con dos anotaciones anuladas. Copia byte a byte del archivo `Ejemplo_Consulta_1_LROE_PF_140_IngresosConFacturaConSG_79732487C_Con_Resultados_Resp.gz` de [ejemplos.7z](https://www.batuz.eus/fitxategiak/batuz/lroe/ejemplos.7z); la huella del paquete y del XML constan en el manifiesto. El obligado y ejercicio originales son 79732487C y 2022. El caso no afirma validez de las firmas TicketBAI para otro obligado.

Fuentes consultadas el 24/10/2026.

En la instancia vertical, la copia de trabajo del caso 1.1 sustituye únicamente el NIF de la cabecera de consulta por el ficticio `12345678Z`; el fixture embebido y los TicketBAI interiores se conservan intactos. Se prueba la lectura de importes y estados, no la validación de esas firmas. El caso 2.1 adapta NIF y nombre del obligado a la identidad ficticia del certificado.
