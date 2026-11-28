---
status: accepted
fecha: 2026-10-25
---

# Cerrar un expediente confirma que la declaración se presentó

El ADR 0013 dejó dicho que un cierre no verifica la presentación: sin justificante en el archivo, el expediente lo seguía pidiendo, y el saldo a compensar del ejercicio anterior solo se leía de un 390 con número de registro. En la primera instancia eso dejaba un aviso permanente en el 1T de 2026 aunque la declaración del 390 de 2025 estaba en el archivo, cuadraba con el libro y el titular sabía que la había presentado. El titular lo resume así: si digo que lo presenté, tiene que valer.

Decidimos que cerrar un expediente es la confirmación del titular de que esa declaración se presentó y es la del archivo. Con el expediente cerrado, la presentación deja de pedir justificante en la cola, y la declaración de un 390 cerrado acredita el saldo a compensar del primer trimestre siguiente igual que un justificante. La confirmación no depende de que el cierre siga vigente: si cambia el libro vuelven los avisos del cálculo, pero lo presentado sigue confirmado.

## Alternativas descartadas

- **Seguir exigiendo el justificante.** Es la prueba más fuerte y se conserva: si está, manda sobre la declaración. Exigirlo siempre convierte un trámite de la sede en un aviso que no se puede quitar desde el producto.
- **Un botón aparte de «lo presenté».** Duplica el cierre, que ya es la decisión del titular sobre una declaración presentada (ADR 0013), con nota e historial.

## Consecuencias

- El cierre individual y en bloque admiten la misma confirmación aunque el estado calculado todavía no sea «presentado». En bloque, el titular selecciona expresamente los expedientes y aporta una nota común; no se seleccionan por defecto. Los que ya tienen un cierre vigente se omiten sin repetir el historial.

- Lo que tiene justificante sigue diciéndolo; lo que solo está confirmado se ve como expediente cerrado, con la nota y la fecha del titular.
- Un cierre no deja en plazo una presentación tardía: el aviso de fuera de plazo se sigue tratando por su cuenta.
- Al decidir sobre un 390 se recalcula `datos/`, porque cambia lo que se sabe del ejercicio siguiente.
- Si la declaración del archivo no fuera la presentada, el titular lo asume al cerrar: es una afirmación suya, no una comprobación del producto.
