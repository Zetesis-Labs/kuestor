# IVA 303/390: qué añade BILA frente a Sede

Consulta pública: 25/10/2026. Comparo el [manual general BILA (2017, pp. 15–25)](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/Instalador/MANUAL%20DE%20AYUDA%20Aplicacion%20BiLA.pdf), los [manuales Sede 303](https://gidak.bizkaia.eus/content/imagenes/iva/MANUALM303AYUDAAPLICACIONIVA1.pdf) y [390](https://gidak.bizkaia.eus/content/imagenes/iva/MANUALM390AYUDAAPLICACIONIVA.pdf), y la [inspección estática de módulos](bila-modulos-349-iva.md). Esta comparación no prueba la interfaz de BILA ni entra en Sede. Los ensayos parciales posteriores de clases Java se registran por separado en el [laboratorio](../../scripts/bila/README.md). «No documentado» no significa «no existe»; el manual BILA es general y advierte que cada modelo define sus salidas.

| Capacidad | Comparación verificable | Estado |
| --- | --- | --- |
| Cálculos y cuotas manuales | Ambos manuales Sede calculan cuotas y permiten introducirlas manualmente; los módulos BILA contienen clases de cálculo. | Sin ventaja exclusiva probada. |
| Compensación, resultado y reparto territorial | Sede 303/390 permite saldo anterior, compensar/devolver/ingresar y porcentaje Bizkaia; BILA contiene entidades y cálculos correspondientes. | Documentado/observado en ambos. |
| Prorrata | Sede 303/390 la recoge; el 390 detalla actividad y porcentaje. BILA contiene reglas y partidas. | Documentado/observado en ambos. |
| Validación | Sede muestra errores bloqueantes y avisos; BILA contiene validadores de 303/390. | Ambos; reglas exactas no comparadas. |
| Importación externa | Sede admite TXT de software según sus [diseños 303/390](bila-contratos-iva.md). El catálogo BILA marca `IMPORTABLE_FORMATO_OFICIAL=0` para ambos. | **Ventaja documentada de Sede** para esta entrada; falta ensayo real. |
| PDF previo/impreso | Sede permite previsualizar antes de presentar; BILA define plantillas PDF y modos de impreso, sin salida ejecutada. | Borrador en ambos; impreso BILA concreto por verificar. |
| Recuperar ejercicio anterior | BILA ofrece recuperar datos de instalaciones anteriores (manual, p. 17). Los manuales Sede no describen ese recorrido. | Posible ventaja operativa BILA; comprobar 303/390. |
| Trabajo local y copias | BILA permite modo local, desactivar Internet y crear/restaurar copias (manual, pp. 2, 17). Sede es aplicación web con autenticación. | Ventaja de plataforma BILA; funcionamiento sin red de estos módulos por ensayar. |
| Exportación/intercambio | BILA exporta declaraciones para otra plataforma BILA y ficheros individuales; Sede documenta importación, no ese intercambio. | Posible ventaja BILA; no equivale a TXT importable por Sede. |
| Presentación colectiva | Manual BILA contempla fichero colectivo del mismo modelo/ejercicio/período; los manuales Sede describen un declarante. | Posible ventaja BILA; disponibilidad vigente de 303/390 y canal por verificar. |

**Respuesta provisional:** no hay una función **fiscal** exclusiva de BILA demostrada para 303/390. Sus diferencias útiles parecen ser trabajo local, copias, recuperación e intercambio/colectivos, sujetas a una prueba por modelo. La Sede ya cubre edición, cálculo, validación, vista previa e importación de software; el [manual BILA de 2017](https://baliabideak.bizkaia.eus/Ogasuna_eta_Finantzak/bila/Instalador/MANUAL%20DE%20AYUDA%20Aplicacion%20BiLA.pdf) menciona BizkaiBai y no acredita por sí solo el canal actual.
