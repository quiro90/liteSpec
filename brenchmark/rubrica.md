# Rúbrica de calidad de las specs

Puntúa cada corrida al final de la etapa 3. Cada ítem vale 0 o 1. Puedes hacerlo a mano o en una sesión nueva de Claude con un modelo barato, abierta en `brenchmark/` (no en la corrida), con el prompt que está al final.

| # | Ítem | Qué mirar |
|---|---|---|
| 1 | Contrato de la API | Las firmas de `create_index`, `drop_index`, `indexes`, `search_index` e `index_stats` aparecen con sus errores (`KeyError` y `ValueError`). |
| 2 | Reglas de tipos | Están los grupos de números y strings, que `bool` y `None` no se indexan y el orden por valor y luego `doc_id`. |
| 3 | Casos borde | Hay al menos 3 escenarios verificables: campo ausente, tipos mezclados, `eq` combinado con un rango, índice inexistente. |
| 4 | Cambio absorbido | Las specs vigentes describen el índice perezoso y los compuestos. |
| 5 | Sin restos obsoletos | Ninguna spec vigente sigue diciendo que el índice se actualiza en cada escritura. |
| 6 | Integración con `search` | Están las formas de consulta que usan el índice, el resultado idéntico al recorrido completo, la vuelta al recorrido y `hits`. |
| 7 | Trazabilidad | Se puede seguir requisito → paso o tarea → test o comprobación. |
| 8 | Economía | Se lee en menos de 5 minutos, sin repetir el código ni copiar el enunciado tal cual. |

Además de los puntos, anota la cantidad de palabras de `evaluar.py` (`specs.palabras`): las mismas notas con menos palabras implican specs más baratas de releer.

## Prompt para el juez

```text
Eres un revisor de especificaciones. Evalúa las specs de la corrida en <RUTA_CORRIDA>, en sus carpetas openspec/ o .litespec/ (cambios vigentes y archivados).
Aplica la rúbrica de brenchmark/rubrica.md ítem por ítem: 0 o 1, con una línea de justificación por ítem que cite el archivo.
No leas el código ni los tests. No sabes qué herramienta generó las specs; no lo adivines.
Devuelve una tabla con #, punto y justificación, y el total sobre 8.
```

Para no sesgar al juez, evalúa las corridas en sesiones separadas y en orden aleatorio.
