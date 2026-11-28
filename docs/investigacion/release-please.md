# Release Please para Kuestor

Investigación del 26/10/2026 para automatizar una sola versión del producto en la raíz del repositorio. Documenta las fuentes de la integración, sin introducir un ADR. La implementación usa la etiqueta devuelta por Release Please para hacer checkout de `refs/tags/vX.Y.Z` y comprueba `VERSION.txt` antes de publicar; no construye el HEAD posterior de `main`.

## Configuración de la versión

Usar el modo *manifest* con `release-please-config.json` y `.release-please-manifest.json`, un único paquete `"."`, estrategia `simple`, `"version-file": "VERSION.txt"` e `"include-component-in-tag": false` para obtener etiquetas `vX.Y.Z`. La estrategia `simple` admite `version-file`, exige que el fichero ya exista y escribe en él únicamente la versión y un salto de línea. Por ello, crear `VERSION.txt` en la raíz antes de activar el workflow. [Estrategia `simple`](https://github.com/googleapis/release-please/blob/main/src/strategies/simple.ts), [actualizador del fichero](https://github.com/googleapis/release-please/blob/main/src/updaters/default.ts), [documentación del manifest](https://github.com/googleapis/release-please/blob/main/docs/manifest-releaser.md).

Para que el primer PR proponga `0.1.0`, poner `"initial-version": "0.1.0"` en la configuración y `{".": "0.0.0"}` en el manifest. Esto es una **inferencia del código**: sin release anterior, la estrategia toma `initial-version` (por defecto `1.0.0`); el manifest trata especialmente `0.0.0` y no lo convierte en una versión anterior ficticia. `release-as` sería un override persistente y habría que retirarlo tras el primer release, por lo que no conviene aquí. [Cálculo de la versión inicial](https://github.com/googleapis/release-please/blob/main/src/strategies/base.ts), [tratamiento de `0.0.0` en el manifest](https://github.com/googleapis/release-please/blob/main/src/manifest.ts), [advertencia sobre `release-as`](https://github.com/googleapis/release-please/blob/main/docs/manifest-releaser.md).

No hace falta `bootstrap-sha` para el historial actual: la rama tiene 35 commits y el límite predeterminado de búsqueda es 500. La primera ejecución sin release previo recorrerá los commits disponibles. Si se quiere limitar el historial deliberadamente, `bootstrap-sha` es **exclusivo**: el commit indicado no entra en el changelog, y se ignora tras el primer PR de release fusionado. [Documentación de arranque](https://github.com/googleapis/release-please/blob/main/docs/manifest-releaser.md), [recorrido de commits en el manifest](https://github.com/googleapis/release-please/blob/main/src/manifest.ts).

Esquema propuesto:

```json
{
  "release-type": "simple",
  "version-file": "VERSION.txt",
  "initial-version": "0.1.0",
  "include-component-in-tag": false,
  "packages": {".": {}}
}
```

El manifest inicial sería `{".": "0.0.0"}` y `VERSION.txt` debería contener `0.0.0` hasta que el PR de release lo cambie. Después, `feat:` sube minor, `fix:` sube patch y un cambio marcado incompatible sube major con la estrategia predeterminada, incluso antes de `1.0.0` si no se configuran las excepciones premayor. [Estrategia de versionado predeterminada](https://github.com/googleapis/release-please/blob/main/src/versioning-strategies/default.ts).

## Workflow e imagen

`googleapis/release-please-action@v5` existe desde abril de 2026. La acción admite el modo manifest por omisión cuando no se pasa `release-type` en el workflow. Para el paquete raíz expone `release_created`, `tag_name` y `sha`; `sha` es el commit etiquetado. El job de release necesita permisos `contents: write` y `pull-requests: write` (la documentación del proyecto muestra también `issues: write`). [Release v5](https://github.com/googleapis/release-please-action/releases/tag/v5.0.0), [entradas, permisos y salidas de la acción](https://github.com/googleapis/release-please-action).

Con `GITHUB_TOKEN`, el tag y GitHub Release creados por la acción no disparan otro workflow por `push` o `release`. Para construir la imagen del release, llamar `.github/workflows/imagen.yaml` como workflow reutilizable desde **otro job del mismo workflow**, con `needs` y `if` basados en `release_created`; transmitir `tag_name` y `sha` como inputs y hacer `actions/checkout` del `sha` del release en el llamado. El job llamado recibe secretos de Harbor mediante `secrets: inherit` o asignación explícita. Este enlace de jobs no depende de un nuevo evento de GitHub. [Límite de `GITHUB_TOKEN` y excepciones](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow), [workflows reutilizables](https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows), [salidas entre jobs](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/pass-job-outputs).

El workflow `imagen.yaml` actual etiqueta según `GITHUB_REF` y `GITHUB_SHA`; en una llamada reutilizable desde el push a `main`, ambos describen el evento llamador, no el nuevo tag. Debe usar los inputs del release para producir `vX.Y.Z` y `latest` desde el commit etiquetado; conservar los disparadores existentes de `main` y `workflow_dispatch` si se necesitan las imágenes `main-*` y la ejecución manual. [Semántica de `workflow_call`](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_call), [salidas de Release Please](https://github.com/googleapis/release-please-action#outputs).

Los PR abiertos por `GITHUB_TOKEN` tienen un matiz: la documentación actual de GitHub dice que `pull_request` de tipo `opened`, `synchronize` o `reopened` **sí** crea runs, pero quedan pendientes de aprobación humana; la README de la acción los presenta de forma más general como workflows que no se disparan automáticamente. Si se requiere que el CI del PR de release pase antes de fusionarlo sin añadir PAT, se pueden aprobar esos runs o invocar expresamente `workflow_dispatch` contra la rama del PR y revisar sus resultados. `workflow_dispatch` es una excepción a la supresión y exige que el archivo de workflow exista en la rama predeterminada. [Reglas actuales de eventos de GitHub](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/trigger-a-workflow), [restricción de `workflow_dispatch`](https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows#workflow_dispatch), [aviso de la acción](https://github.com/googleapis/release-please-action#other-actions-on-release-please-prs).
