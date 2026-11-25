---
status: accepted
fecha: 2026-10-26
---

# Cada modelo fiscal es un paquete Go independiente de su integración en Kuestor

R07 comenzó como interoperabilidad de los recorridos actuales de Kuestor con
BILA. El titular precisa que quiere reproducir la funcionalidad de cada módulo
fiscal Java en un paquete Go independiente y terminar primero el 349 completo.
Decidimos separar la biblioteca del modelo de la integración en el producto:
la equivalencia funcional del paquete y la disponibilidad en Kuestor tienen
criterios de cierre distintos.

Los paquetes tendrán entrada pública propia en `modelos/modelo349`,
`modelos/modelo110`, `modelos/modelo190`, `modelos/modelo303` y
`modelos/modelo390`. Inicialmente comparten el `go.mod` del repositorio; no
requieren repositorios, servicios ni versiones de módulo Go separados. Se crean
cuando se implemente su primer comportamiento, sin paquetes vacíos. No importan
`internal/` de Kuestor ni exponen tipos LROE, expedientes o almacenamiento. Los
importes se representan exactamente; la interfaz no usa coma flotante.

Cada paquete posee los datos de su declaración, cálculos y transformaciones,
validaciones, lectura y generación de formatos y documentos del modelo. Recibe
los datos y decisiones necesarios de forma explícita; devuelve resultados,
incidencias y artefactos. La dependencia de una biblioteca PDF o de utilidades
compartidas no lo acopla al producto. Solo se comparte lógica entre modelos
cuando existan comportamientos comunes comprobados, no mediante un motor
fiscal genérico anticipado.

Kuestor actúa como adaptador: obtiene y traduce datos del LROE y decisiones del
titular, muestra las pantallas, controla permisos, conserva versiones y
originales y gestiona VIES/ROI y las actuaciones externas. La biblioteca no
requiere arrancar Kuestor, PostgreSQL, S3, BILA ni Java. El laboratorio Java es
una referencia de pruebas independiente. Esta decisión mantiene el núcleo
puro del ADR 0007, ampliándolo a bibliotecas públicas fuera de `internal/`.

## Alcance y cierre

El paquete 349 debe cubrir la funcionalidad del módulo oficial de la versión y
ejercicio fijados, incluidas todas sus claves, rectificaciones, modalidades y
salidas aplicables, aunque el adaptador actual de Kuestor solo admita compras
A/I. El recorte A/I no cierra R07. Los paquetes 303/390 siguen el mismo criterio de equivalencia funcional de su modelo, aunque su integración tenga una matriz fiscal más limitada. El alcance de 110/190 sigue limitado a
profesionales: esta separación no incorpora nóminas ni empleados.

Se inventaría cada capacidad y se contrasta Go con el original Java: entradas,
resultados, rechazos y documentos. Lo no implementado o no comprobado queda
pendiente, no excluido por falta de uso en la interfaz. Una diferencia
intencionada frente al original necesita explicación y fundamento. La
compatibilidad se declara por ejercicio y versión, sin prometer todos los
paquetes históricos.

No se replica la plataforma BILA: instalador, interfaz Java, base de datos,
actualizaciones, firma y transporte de presentaciones son responsabilidades
externas. Conservar y recuperar una declaración se resuelve con sus datos y
formatos completos; no exige copiar el esquema SQLite de BILA. La lectura de
un XML interno no acredita que Hacienda lo acepte como presentación.

La integración posterior en Kuestor no forma parte del criterio de terminación
de la biblioteca. Tampoco se anuncia aceptación en Sede por haber alcanzado
paridad local con Java. El estado actual del código sigue siendo parcial; esta
decisión no afirma que los paquetes ya estén extraídos ni implementados.
