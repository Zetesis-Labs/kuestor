# Changelog

## [0.15.0](https://github.com/Zetesis-Labs/kuestor/compare/v0.14.0...v0.15.0) (2026-12-06)


### Features

* **mcp:** manual calificar-gastos con el criterio fiscal de Bizkaia ([2501814](https://github.com/Zetesis-Labs/kuestor/commit/2501814ac4c3a888992ee3d74942422a428824e8))


### Bug Fixes

* **mcp:** manuales al día con el código y con la normativa de Bizkaia ([472aeac](https://github.com/Zetesis-Labs/kuestor/commit/472aeac8fa9103c3fd54f16f9cb37952b58b69cd))
* **mcp:** textos para agentes que no cuadraban con el código ([f2a4991](https://github.com/Zetesis-Labs/kuestor/commit/f2a4991efefa4abf11638cd7be6781fc7abde8bb))

## [0.14.0](https://github.com/Zetesis-Labs/kuestor/compare/v0.13.1...v0.14.0) (2026-12-05)


### ⚠ BREAKING CHANGES

* **mcp:** las herramientas MCP indice, leer_dato, calendario y expedientes ya no existen; un agente las sustituye por un programa de «calcular».

### Features

* **mcp:** kuestor.hoy() y los campos de expediente que faltaban en calcular ([8e006cf](https://github.com/Zetesis-Labs/kuestor/commit/8e006cf88b124293841f6330174873409eda2515))
* **mcp:** manuales para agentes como skills del MCP ([6bef2c7](https://github.com/Zetesis-Labs/kuestor/commit/6bef2c70dc495b8b1664675b18b1a9cb175c8327))
* **mcp:** retirar indice, leer_dato, calendario y expedientes en favor de calcular ([fb93a21](https://github.com/Zetesis-Labs/kuestor/commit/fb93a21debb894c66ccae4655ed814245edcefee))

## [0.13.1](https://github.com/Zetesis-Labs/kuestor/compare/v0.13.0...v0.13.1) (2026-12-05)


### Bug Fixes

* **mcp:** el 4T del IVA remite al 390 en calcular ([d242f9c](https://github.com/Zetesis-Labs/kuestor/commit/d242f9cd3dcbda42c483c9f101c7017a6a31f980))
* **mcp:** kuestor.texto da null si el PDF no tiene texto legible ([b4ee86f](https://github.com/Zetesis-Labs/kuestor/commit/b4ee86fb8038fde2badce3ab19ac0eebd830527f))

## [0.13.0](https://github.com/Zetesis-Labs/kuestor/compare/v0.12.0...v0.13.0) (2026-12-05)


### Features

* **importar:** texto literal de todos los PDF de los originales ([2bdbb56](https://github.com/Zetesis-Labs/kuestor/commit/2bdbb566d31b0abf7b33e413c074e22117529851))
* **mcp:** colecciones del libro y biblioteca de cálculo ([6396ed8](https://github.com/Zetesis-Labs/kuestor/commit/6396ed81ed245291f618cc22c5584b8bbd07835b))
* **mcp:** herramienta calcular ([f76d017](https://github.com/Zetesis-Labs/kuestor/commit/f76d0177522bbc3e8a18b5c1078e5db9f005edb4))
* **mcp:** interpretaciones de los documentos ([dee9abb](https://github.com/Zetesis-Labs/kuestor/commit/dee9abb281f2fe8913e0ec8041a8cfd1efb33bb4))
* **mcp:** intérprete embebido para los programas de los agentes ([a295eec](https://github.com/Zetesis-Labs/kuestor/commit/a295eece2da4c7b336a70b6199ec3566987e7f25))
* **mcp:** ver y retirar los agentes del propio usuario ([3b16ba8](https://github.com/Zetesis-Labs/kuestor/commit/3b16ba8477d6b1badd03df7fac762a6c509f9a8c))
* **panel:** ver y borrar la interpretación junto al documento ([2f583be](https://github.com/Zetesis-Labs/kuestor/commit/2f583beb4a7a316f090f9edbdc689a33440394d3))


### Bug Fixes

* **mcp:** el tope de memoria del proceso del programa falla a la vista ([820ad7e](https://github.com/Zetesis-Labs/kuestor/commit/820ad7e2ee5d2d89454f63ba565ef1426982dc7f))

## [0.12.0](https://github.com/Zetesis-Labs/kuestor/compare/v0.11.0...v0.12.0) (2026-11-30)


### Features

* **mcp:** entrada OAuth propia en el servidor y puente local en el escritorio ([09ab5e8](https://github.com/Zetesis-Labs/kuestor/commit/09ab5e8029e2ba0c730fad49c6f94564049c7cea))
* **panel:** autorizar agentes y verlos en Conexiones ([2f4e750](https://github.com/Zetesis-Labs/kuestor/commit/2f4e750009c079bd973db381f3f07b8ecb703c67))

## [0.11.0](https://github.com/Zetesis-Labs/kuestor/compare/v0.10.0...v0.11.0) (2026-11-29)


### Features

* **lroe:** la sincronización consulta desde el ejercicio que se elija ([9d6b6e9](https://github.com/Zetesis-Labs/kuestor/commit/9d6b6e9b2d65e4561bc4dcf09a32230c5c771d84))
* **panel:** la primera pantalla elige desde qué año traer el libro ([3fa802d](https://github.com/Zetesis-Labs/kuestor/commit/3fa802dc765f7ce8c54fd588b1bf95b372fe0c37))
* **panel:** la primera pantalla ofrece dos formas claras de traer el libro ([1de111b](https://github.com/Zetesis-Labs/kuestor/commit/1de111ba4012b3581413d4398bb94286015cbaeb))


### Bug Fixes

* **estructurar:** un bien que el libro arrastra de otro año no abre ese ejercicio ([16ea0c1](https://github.com/Zetesis-Labs/kuestor/commit/16ea0c1e9071bc03dca11ef18f360192fbdbbc14))

## [0.10.0](https://github.com/Zetesis-Labs/kuestor/compare/v0.9.1...v0.10.0) (2026-11-28)


### Features

* **bd:** lecturas y escrituras para copiar y restaurar una instalación en los dos motores ([31d24ae](https://github.com/Zetesis-Labs/kuestor/commit/31d24aeb005a2d5394335621321e0623b14ffa9c))
* **copia:** copia portable y cifrada de toda la instalación ([1af8de0](https://github.com/Zetesis-Labs/kuestor/commit/1af8de0a52697c85fe050360245fc7eab4d2ee65))
* **copia:** orden kuestor copia y copias del escritorio ([9dc39d2](https://github.com/Zetesis-Labs/kuestor/commit/9dc39d2b4949dbf35e578fe4290d2a121849007a))
* **escritorio:** copias en la primera pantalla y copia automática al cerrar ([247d8fb](https://github.com/Zetesis-Labs/kuestor/commit/247d8fbd6d955207cf4042ebfb5a41fb89b836ae))
* **panel:** descarga de la copia de seguridad desde Conexiones ([06c861a](https://github.com/Zetesis-Labs/kuestor/commit/06c861a8abec126ff297f2422b2ee8b575acef07))


### Bug Fixes

* **licencias:** los avisos de terceros cubren todo lo que se distribuye ([771c8cc](https://github.com/Zetesis-Labs/kuestor/commit/771c8ccf79735a893397568d79b5dce194ea1435))

## [0.9.1](https://github.com/Zetesis-Labs/kuestor/compare/v0.9.0...v0.9.1) (2026-11-28)


### Bug Fixes

* **acceso:** quien no termina la entrada de escritorio no ocupa nada en el servidor ([0ff36cd](https://github.com/Zetesis-Labs/kuestor/commit/0ff36cdad0083a72ec4073957459060446878208))
* **bd:** en SQLite solo la unicidad cuenta como «ya existe» ([041a107](https://github.com/Zetesis-Labs/kuestor/commit/041a107a3f255a69e07d77de7bc6a585c7a6026f))
* **bd:** todas las conexiones de SQLite exigen las claves foráneas ([d0749d7](https://github.com/Zetesis-Labs/kuestor/commit/d0749d7a8258e4147c86ac4fb60e7d85bdb5de62))
* **escritorio:** la ventana anota sus fallos y no sale con 0 si el servidor no cierra bien ([90206a7](https://github.com/Zetesis-Labs/kuestor/commit/90206a7eaf1e2d21827da15021773309182f907e))
* **servir:** un apagado que no termina a tiempo sale con código 1 ([3f064cb](https://github.com/Zetesis-Labs/kuestor/commit/3f064cbfbec06e0a02898bf5bd74732c00a03431))

## [0.9.0](https://github.com/Zetesis-Labs/kuestor/compare/v0.8.0...v0.9.0) (2026-11-28)


### Features

* **escritorio:** icono de Kuestor, la hoja de roble como pluma sobre marfil ([202eebf](https://github.com/Zetesis-Labs/kuestor/commit/202eebfc9b10b5a06345610f20e839e9d59aae72))
* **panel:** identidad visual de Kuestor ([05cecb5](https://github.com/Zetesis-Labs/kuestor/commit/05cecb51ffef461988382d432ef4826827e6e95a))


### Bug Fixes

* **escritorio:** el icono de la aplicación entra en el repositorio ([f82664d](https://github.com/Zetesis-Labs/kuestor/commit/f82664dea75c989a65a60a2e08a93a36f1c16f7e))
* **escritorio:** el paquete declara sus iconos y Windows encuentra el .ico ([1f4e130](https://github.com/Zetesis-Labs/kuestor/commit/1f4e13032629e26b540d7adddf34a3e9acb3a300))

## [0.8.0](https://github.com/Zetesis-Labs/kuestor/compare/v0.7.1...v0.8.0) (2026-11-28)


### Features

* aplicación de escritorio para Windows y macOS, con base local SQLite opcionalmente cifrada o entrada en un servidor remoto ([c1b7696](https://github.com/Zetesis-Labs/kuestor/commit/c1b7696928773dea2b2737a06f26969a42685902))
* cada versión publica la imagen en ghcr.io y los instaladores de escritorio ([c1b7696](https://github.com/Zetesis-Labs/kuestor/commit/c1b7696928773dea2b2737a06f26969a42685902))
* el panel explica qué falta cuando todavía no hay ninguna consulta del LROE ([c1b7696](https://github.com/Zetesis-Labs/kuestor/commit/c1b7696928773dea2b2737a06f26969a42685902))
* la aplicación se publica con licencia GPLv3 y modelos/ sigue con MIT ([c1b7696](https://github.com/Zetesis-Labs/kuestor/commit/c1b7696928773dea2b2737a06f26969a42685902))
* primera versión pública de Kuestor ([c1b7696](https://github.com/Zetesis-Labs/kuestor/commit/c1b7696928773dea2b2737a06f26969a42685902))

## 0.7.1 (2026-11-25)

### Bug Fixes

* las ventas a la UE entran en el 349 con la base de su desglose
* una factura emitida no sujeta ya no rompe la importación

## 0.7.0 (2026-11-25)

Primera versión con el nombre Kuestor. Las versiones de la 0.1.0 a la 0.6.0 se publicaron con el nombre Agress en el repositorio privado donde se desarrolló el producto, y la 0.7.0 y la 0.7.1 antes de abrir este repositorio; su historial no se publica.
