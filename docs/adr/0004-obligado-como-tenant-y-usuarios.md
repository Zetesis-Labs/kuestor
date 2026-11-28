---
status: accepted
fecha: 2026-10-22
---

# La unidad de aislamiento es el obligado tributario; los usuarios son personas con acceso a él

El titular pide que el producto sea multiusuario desde el principio aunque hoy lo use una sola persona. Multiusuario y multiobligado no son lo mismo: una gestoría lleva varios obligados y un obligado puede dar acceso a varias personas. Decidimos que toda fila de datos pertenece a un **obligado** (identificado por su NIF y territorio) y que los **usuarios** son identidades que entran al sistema y tienen una **pertenencia** a uno o más obligados con un rol (titular, colaborador o lectura). Hacerlo ahora cuesta tres tablas y una columna por tabla; hacerlo después costaría reescribir cada consulta.

## Consecuencias

- El «dale» de un envío real al LROE o de una presentación es de un usuario con rol titular, y queda registrado quién y cuándo.
- El proveedor de identidad queda abierto; el modelo solo exige un identificador estable de usuario.
- Nada en el código conoce a un obligado concreto: ni su NIF, ni sus rutas, ni su catálogo de documentos.
