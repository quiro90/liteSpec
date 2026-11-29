# Resultados del benchmark

[English](RESULTS.md) | Español

## Resumen

LiteSpec v0.1.9 y [OpenSpec](https://github.com/Fission-AI/OpenSpec) resolvieron la misma tarea con el mismo resultado: 57 de 57 tests ocultos en todas las corridas. LiteSpec lo hizo **más rápido, con menos de la mitad de texto de especificación y con un costo igual o menor**.

| Con Sonnet | OpenSpec | LiteSpec |
|---|---|---|
| Tests ocultos | 57/57 | 57/57 |
| Tiempo | 6m30s | **5m43s (−12 %)** |
| Costo (USD) | 1,42 | **1,20 (−15 %)** |
| Tokens nuevos | 174K | **143K (−18 %)** |
| Texto de spec (palabras) | 2.960 | **1.197 (−60 %)** |

| Con Opus | OpenSpec | LiteSpec |
|---|---|---|
| Tests ocultos | 57/57 | 57/57 |
| Tiempo | 11m34s | **10m54s (−6 %)** |
| Costo (USD) | 4,44 | **4,40 (−1 %)** |
| Tokens nuevos | 251K | **236K (−6 %)** |
| Texto de spec (palabras) | 5.509 | **2.885 (−48 %)** |

Promedios de 2 corridas por variante, salvo LiteSpec con Opus (1 corrida). Es un benchmark simple, de una sola tarea: tómalo como un indicio.

## La prueba

- **Proyecto:** [tinydb](https://github.com/msiemens/tinydb) v4.9.0, en Python, con unas 2.300 líneas y 218 tests.
- **Tarea**, en tres etapas y en la misma sesión:
  1. Índices secundarios ordenados con búsqueda binaria.
  2. **Cambio de decisión:** el índice pasa a ser perezoso y se agregan índices compuestos.
  3. `search()` usa los índices sin cambios visibles para el usuario; se documenta y se archiva.
- **Evaluación:** 57 tests ocultos que el agente no ve. Comparan contra un recorrido completo con datos aleatorios e incluyen pruebas de rendimiento.
- **Ejecución:** `claude -p`, sin intervención humana, con Claude Sonnet y con Claude Opus como agente principal.

LiteSpec nació mirando cómo funciona OpenSpec, y le debe el ciclo de explorar, proponer, aplicar y archivar. OpenSpec deja documentación más completa (propuesta, diseño, specs y tareas); LiteSpec apunta a lo mínimo necesario para ejecutar y retomar el trabajo.

## De v0.1.8 a v0.1.9

v0.1.9 corre solo los tests de cada paso y la suite completa una vez, al final, y actualiza la spec una vez por paso.

| Con Sonnet | Corridas de tests | Costo (USD) | Tiempo |
|---|---|---|---|
| LiteSpec v0.1.8 (4 corridas) | 12 a 14 | 1,30 | 6m40s |
| **LiteSpec v0.1.9** (2 corridas) | **6 y 7** | **1,20** | **5m43s** |

## Todas las corridas

| Corrida | Versión | Modelo | Tokens nuevos¹ | USD² | Tiempo | Tests ocultos | Tests propios | Palabras de spec | Líneas |
|---|---|---|---|---|---|---|---|---|---|
| openspec-1 | — | Sonnet | 181.8K | 1,52 | 7m01s | 57/57 | +45 | 3.479 | +1.106 |
| openspec-3 | — | Sonnet | 166.1K | 1,32 | 6m00s | 57/57 | +19 | 2.441 | +863 |
| litespec-1 | v0.1.8 | Sonnet | 147.9K | 1,26 | 6m15s | 57/57 | +24 | 1.186 | +909 |
| litespec-2 | v0.1.8 | Sonnet | 176.9K | 1,58 | 8m13s | 57/57 | +51 | 991 | +1.161 |
| litespec-4³ | v0.1.8 | Sonnet | 141.8K | 1,10 | 5m16s | 57/57 | +19 | 619 | +789 |
| litespec-5³ | v0.1.8 | Sonnet | 150.4K | 1,27 | 6m54s | 57/57 | +22 | 1.317 | +819 |
| litespec-6 | v0.1.9 | Sonnet | 141.4K | 1,20 | 5m55s | 57/57 | +37 | 1.384 | +761 |
| litespec-7 | v0.1.9 | Sonnet | 145.3K | 1,20 | 5m31s | 57/57⁴ | +27 | 1.010 | +828 |
| openspec-2 | — | Opus | 231.1K | 4,16 | 10m18s | 57/57 | +158 | 5.160 | +1.638 |
| openspec-4 | — | Opus | 270.3K | 4,72 | 12m50s | 57/57 | +143 | 5.857 | +2.056 |
| litespec-3 | v0.1.8 | Opus | 238.7K | 4,31 | 11m25s | 57/57 | +221 | 2.675 | +1.710 |
| litespec-8 | v0.1.9 | Opus | 236.4K | 4,40 | 10m54s | 57/57 | +20 | 2.885 | +1.266 |

¹ Tokens nuevos = input + escritura de caché + output.
² `total_cost_usd` que informa `claude -p` al cerrar la etapa 3, para la sesión completa.
³ Usaron una versión anterior de las reglas, que además marcaba cada paso con una etiqueta de dificultad.
⁴ En las etapas 1 y 2 falló 2 y 4 tests ocultos; terminó con 57/57.

Todas las corridas mantuvieron la suite original sin regresiones y actualizaron la documentación (`usage.rst` y `changelog.rst`).

## Delegación (descartada)

Una versión anterior delegaba los pasos simples en subagentes de modelos más baratos. Costó entre un 31 % y un 59 % más, porque cada subagente vuelve a leer el contexto desde cero, y se eliminó. Esos datos están en el historial de git (commit `5742571` y anteriores).

## Archivos

- [Cómo correr el benchmark](README.md)
- Prompts de las etapas: [1](etapas/1.md), [2](etapas/2.md), [3](etapas/3.md)
- [Reporte por etapa y por modelo](resultados/REPORTE.md) y datos en crudo en [`resultados/`](resultados/)
- [Rúbrica de calidad de specs](rubrica.md), pendiente de aplicar

Para reproducirlo: `pwsh -File setup.ps1`, y después `pwsh -File correr.ps1 -Corrida <carpeta> -Modelo <opus|sonnet>` por variante.
