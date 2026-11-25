# Consulta de NIF-IVA en VIES

La [Comisión Europea publica el contrato WSDL de VIES](https://ec.europa.eu/taxation_customs/vies/checkVatService.wsdl). La operación `checkVat` recibe `countryCode` y `vatNumber` sin prefijo, y devuelve ambos campos, `requestDate` y `valid`. `requestIdentifier` solo figura en `checkVatApproxResponse`; una consulta básica no obtiene referencia. El enlace del WSDL a la operación SOAP usa HTTP; Kuestor llama al mismo servicio mediante HTTPS.

La [guía oficial de VIES](https://europa.eu/youreurope/business/finance-and-tax/vat/check-vat-number-vies/index_en.htm) distingue un número no registrado de una consulta temporalmente indisponible y recomienda conservar la comprobación. VIES consulta bases nacionales; un `valid=false` expresa el resultado comunicado por el servicio, no una conclusión propia de Kuestor. Los fallos HTTP, SOAP, XML incompleto, identidad discordante y tiempo agotado se muestran como `no_disponible` y no se convierten en `no_valido`.

El [portal VIES de la Comisión](https://ec.europa.eu/taxation_customs/vies/?lang=en) admite números de Irlanda del Norte con prefijo `XI`; dejó de validar `GB` en 2021. Para Grecia, el código de NIF-IVA es `EL`, aunque otras fuentes del LROE pueden identificar el país como `GR`. El cliente normaliza ese alias, mayúsculas, espacios y un prefijo nacional coincidente antes de consultar.

El paquete `internal/vies` solo consulta `checkVat`, no recoge nombre ni dirección y no transmite un NIF-IVA del solicitante. Su resultado conserva el número consultado, el instante UTC local, la fecha comunicada por VIES y el estado; deja la referencia vacía si la operación no la aporta. Las pruebas locales usan un servidor HTTP de contrato dentro del proceso. Las pruebas de contrato ficticias no usan datos de una instancia. La consulta real opcional se documenta por separado a continuación.

## Contrato oficial de pruebas

El [WSDL oficial de `checkVatTestService`](https://ec.europa.eu/taxation_customs/vies/checkVatTestService.wsdl) documenta los números ficticios `100` (válido), `200` (no válido) y `300` (`SERVICE_UNAVAILABLE`), comunes a todos los países admitidos. Indica el servicio en `/taxation_customs/vies/test-services/checkVatTestService`; se usa su variante HTTPS. `100` y `200` tienen tres caracteres y cumplen la longitud mínima del cliente, por lo que no se cambia la validación de producción para probarlos.

`TestContratoOficialVIES` solo se conecta cuando `KUESTOR_TEST_VIES=1`. El 24/10/2026 pasó con los tres números ficticios desde el devcontainer mediante `docker exec -e KUESTOR_TEST_VIES=1 kuestor_devcontainer-app-1 bash -lc 'cd /workspace && go test ./internal/pruebas/remoto -run TestContratoOficialVIES -count=1 -v'`. La suite ordinaria omite esa prueba y no accede a VIES. El parser acepta `requestDate` con fecha sola, sufijo `Z` o zona `±hh:mm` conforme a `xsd:date`, y conserva el literal recibido.

El contrato remoto vive en `internal/pruebas/remoto/vies_test.go`, junto con los demás contratos oficiales excluidos de la suite local.

## Proveedor real autorizado

`TestContratoVIESProveedorReal` consulta el endpoint de producción con el cliente de Kuestor y exige una respuesta positiva, la misma identidad y fecha de respuesta. Se activa únicamente con `KUESTOR_TEST_VIES_REAL=1` y `KUESTOR_TEST_VIES_PROVEEDOR` apuntando a un JSON privado con `pais` y `nif_iva`. No hay identificadores reales incorporados al código. `KUESTOR_TEST_VIES_RESULTADO` permite conservar la respuesta en un fichero privado con permisos 0600. El 24/10/2026 pasó en 0,47 s con un proveedor de la instancia, autorizado expresamente por el titular; la respuesta confirmó validez y fecha `2026-10-24+02:00`. La evidencia queda fuera de Git. Es una comprobación actual, no una garantía de validez futura o histórica.
