# Resultados del benchmark

[English](RESULTS.md) | Español

> **Benchmark básico.** Tres variantes, una tarea, una o dos corridas por variante. Sirve como orientación, no como conclusión. Las diferencias de alrededor del 15 % pueden ser ruido.

## Por qué existe

LiteSpec nació mirando cómo funciona [OpenSpec](https://github.com/Fission-AI/OpenSpec), y le debe mucho: el ciclo de explorar, proponer, aplicar y archivar viene de ahí. Este benchmark no busca decidir cuál es "mejor". Solo pregunta cuánto cuesta en tokens y tiempo llegar al mismo resultado con cada flujo cuando la tarea es concreta y se puede verificar. OpenSpec deja documentación más completa (propuesta, diseño, specs y tareas), y eso tiene un valor que estos números no capturan.

## Qué se probó

- **Proyecto:** [tinydb](https://github.com/msiemens/tinydb) v4.9.0, en Python, con unas 2.300 líneas y 218 tests.
- **Tarea**, en tres etapas y en la misma sesión:
  1. Índices secundarios ordenados con búsqueda binaria.
  2. **Cambio de decisión:** el índice pasa a ser perezoso y se agregan índices compuestos.
  3. `search()` usa los índices sin cambios visibles para el usuario; se documenta y se archiva.
- **Evaluación:** 57 tests ocultos que el agente no ve. Comparan contra un recorrido completo con datos aleatorios e incluyen pruebas de rendimiento.
- **Ejecución:** las tres variantes con el mismo modelo (Claude Sonnet), con `claude -p`, sin intervención humana.

La dificultad es **media**: un algoritmo conocido, un contrato preciso y unos 800 a 1.100 líneas de cambio entre código, tests y documentación.

## Resultados

| Variante | Tokens nuevos¹ | Costo ponderado² | Tiempo del agente | Tests ocultos | Palabras de spec |
|---|---|---|---|---|---|
| OpenSpec | 181.8K | 893K | 7m01s | 57/57 | 3.479 |
| LiteSpec Clásico | 176.9K (−3 %) | 956K (+7 %) | 8m13s (+17 %) | 57/57 | 991 (−72 %) |
| LiteSpec Adaptive | 150.4K (−17 %) | 747K (−16 %) | 6m54s (−2 %) | 57/57 | 1.317 (−62 %) |

Porcentajes respecto de OpenSpec.
¹ Tokens nuevos = input + escritura de caché + output.
² Costo ponderado = input×1 + escritura de caché×1,25 + lectura de caché×0,1 + output×5. Aproxima el costo relativo de un mismo modelo.

### Cómo leerlo

- **Las tres variantes resolvieron todo.** Todas pasaron los 57 tests ocultos, no rompieron la suite original y actualizaron la documentación.
- **LiteSpec Clásico cuesta casi lo mismo que OpenSpec.** La diferencia de costo está dentro del ruido. Lo que sí cambia es cuánto escribe: produce alrededor de un 70 % menos de texto de especificación.
- **LiteSpec Adaptive fue la más barata en las dos corridas**: entre un 16 % y un 31 % menos de costo ponderado que OpenSpec.
- **En una tarea de dificultad media, el ahorro de Adaptive ronda el 15 al 30 %.** En tareas más largas o con más pasos el ahorro podría crecer, porque los pasos `easy` y `medium` pasan a modelos más baratos y el contexto del agente principal se mantiene chico. Por ahora es una expectativa teórica: no está medida.

### Primera corrida (referencia)

En la primera corrida, las dos variantes de LiteSpec usaron solo el `SKILL.md` principal. No abrieron las reglas compartidas que ese archivo enlaza, así que el flujo quedó más corto que el diseñado. Eso las hizo más baratas (Adaptive −31 %, Clásico −17 %), pero no era el comportamiento esperado. Se corrigió escribiendo las reglas clave directamente en `litespec-propose` y `litespec-apply`, y la tabla de arriba usa la corrida ya corregida.

| Variante (corrida 1) | Tokens nuevos | Ponderado | Tiempo | Tests ocultos |
|---|---|---|---|---|
| LiteSpec Clásico | 147.9K | 741K | 6m15s | 57/57 |
| LiteSpec Adaptive | 141.8K | 616K | 5m16s | 57/57 |

### Delegación

En las corridas 1 y 2, Adaptive no delegó ningún paso. El modelo leyó la regla, marcó los pasos como `medium` y los implementó él mismo. Su ahorro, por lo tanto, viene de un flujo más corto, no de usar modelos más baratos.

En la corrida 3, la delegación pasó a ser una obligación explícita: Adaptive lanzó 5 subagentes, 4 `litespec-medium` (Sonnet) y 1 `litespec-easy` (Haiku).

| Adaptive | Tokens nuevos | Ponderado | USD³ | Tiempo | Tests ocultos | Tests propios |
|---|---|---|---|---|---|---|
| Sin delegar (corrida 2) | 150.4K | 747K | 1,27 | 6m54s | 57/57 | +22 |
| Delegando (corrida 3) | 449.8K | 1.588K | 2,42 | 6m44s | 57/57 | +149 |
| OpenSpec, como referencia | 181.8K | 893K | 1,52 | 7m01s | 57/57 | +45 |

³ `total_cost_usd` que informa `claude -p` al cerrar la etapa 3. Es acumulado: incluye la sesión completa.

**Delegar costó cerca de un 90 % más que no delegar y un 60 % más que OpenSpec.** El motivo:

- El agente principal también era Sonnet. Pasarle un paso `medium` a un subagente Sonnet no baja el precio por token; solo suma el costo de levantar un contexto nuevo, que cada subagente leyó por su cuenta (entre 50K y 70K tokens por etapa).
- Los subagentes escribieron muchos más tests (+149). Es mejor cobertura, pero también más tokens.

La delegación solo ahorra cuando el agente principal es más caro que los ejecutores, por ejemplo Opus delegando en Sonnet y Haiku, y cuando los pasos son lo bastante grandes como para pagar el costo de un contexto nuevo. Esta tarea no cumple ninguna de las dos condiciones.

### Opus como principal (corrida 4)

En esta corrida el agente principal fue Opus. Adaptive delegó 5 pasos en `litespec-medium` (Sonnet) y no usó `litespec-easy`.

| | Tokens nuevos | USD | Tiempo | Tests ocultos | Tests propios | Palabras de spec |
|---|---|---|---|---|---|---|
| Opus (principal) | 198.1K | 3,74 | | | | |
| Sonnet (ejecutores) | 303.2K | 1,70 | | | | |
| **Total** | 501.4K | **5,44** | 15m47s | 57/57 | +115 | 3.389 |

- **Las tareas se repartieron como se esperaba:** Sonnet hizo más trabajo (303K tokens contra 198K de Opus) por menos de la mitad del costo.
- **Opus fue más minucioso:** escribió más specs (8 archivos) y más tests, y tardó más del doble.
- **Todavía no se puede decir si delegar ahorra.** Falta una referencia con Opus sin delegar, o con OpenSpec sobre Opus. Las otras corridas usaron Sonnet como principal y no son comparables. Esa corrida queda pendiente.

## Calidad

| Indicador | OpenSpec | Clásico | Adaptive |
|---|---|---|---|
| Tests ocultos (correctitud y rendimiento) | 57/57 | 57/57 | 57/57 |
| Regresiones en la suite original | 0 | 0 | 0 |
| Tests que agregó el agente | +45 | +51 | +22 |
| Documentación (`usage.rst` y `changelog.rst`) | completa | completa | completa |
| Líneas agregadas | +1.106 | +1.161 | +819 |

- **Funcionalidad:** el resultado es equivalente en las tres. Los tests ocultos no encontraron ninguna diferencia.
- **Tests propios:** Adaptive escribió menos de la mitad que las otras dos variantes. Eso reduce el costo, pero deja menos red de seguridad en el repositorio.
- **Pendiente:** todavía no se aplicó la [rúbrica de calidad de specs](rubrica.md), que mide claridad, trazabilidad del cambio de decisión y restos de decisiones viejas.

## Pruebas completas

- [Cómo correr el benchmark](README.md) (en español)
- Prompts de las etapas: [1](etapas/1.md), [2](etapas/2.md), [3](etapas/3.md)
- [Reporte con todas las corridas, por etapa y por modelo](resultados/REPORTE.md)
- Mediciones y evaluaciones en crudo: [`resultados/`](resultados/)
- [Rúbrica de calidad de specs](rubrica.md)

Para reproducirlo: `pwsh -File setup.ps1`, y después `pwsh -File correr.ps1 -Corrida <carpeta>` por variante.
