# Changelog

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
