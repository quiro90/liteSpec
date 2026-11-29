# Benchmark: OpenSpec vs LiteSpec

Compara dos flujos de specs sobre la misma tarea y el mismo código base. Mide tokens (lo principal), tiempo de trabajo del agente, calidad del código y calidad de las specs.

| Variante | Plantilla | Qué trae |
|---|---|---|
| `openspec` | `openspec/` | `openspec/config.yaml` y usa las skills globales `openspec-*` |
| `litespec` | `litespec/` | Skills `litespec-*` |

## Resultados

Misma tarea (índices en tinydb, con un cambio de decisión a mitad de camino) y mismo resultado: 57 de 57 tests ocultos. LiteSpec v0.1.9 fue más rápido, escribió menos de la mitad de spec y costó lo mismo o menos.

| Con Sonnet | OpenSpec | LiteSpec |
|---|---|---|
| Tests ocultos | 57/57 | 57/57 |
| Tiempo | 6m30s | **5m43s (−12 %)** |
| Costo (USD) | 1,42 | **1,20 (−15 %)** |
| Texto de spec (palabras) | 2.960 | **1.197 (−60 %)** |

| Con Opus | OpenSpec | LiteSpec |
|---|---|---|
| Tests ocultos | 57/57 | 57/57 |
| Tiempo | 11m34s | **10m54s (−6 %)** |
| Costo (USD) | 4,44 | **4,40 (−1 %)** |
| Texto de spec (palabras) | 5.509 | **2.885 (−48 %)** |

Detalle completo: [RESULTADOS.md](RESULTADOS.md) · [RESULTS.md](RESULTS.md) (English).

## La tarea

El proyecto base es [tinydb](https://github.com/msiemens/tinydb) v4.9.0, en Python: unos 10 módulos, 2300 líneas y 218 tests. Es lo bastante chico para el presupuesto, pero obliga a buscar en el código.

| Etapa | Qué pide | Qué se mide |
|---|---|---|
| [1](etapas/1.md) | Índices secundarios ordenados con búsqueda binaria, mantenidos en cada escritura | Planificar e implementar un algoritmo |
| [2](etapas/2.md) | **Cambio de decisión**: el índice pasa a ser perezoso y se agregan índices compuestos | Cuánto cuesta revisar specs y código ya hechos, y si quedan restos de la decisión anterior |
| [3](etapas/3.md) | `search()` usa los índices sin cambios para el usuario; documentar, verificar y archivar | Cerrar el trabajo |

Los tests ocultos (57 casos) y la implementación de referencia están **fuera de este repositorio**, en `..\..\liteSpec-bench-privado\`, para que ningún agente pueda leerlos. Comparan contra un recorrido completo con datos aleatorios e incluyen pruebas de rendimiento. Contra la referencia pasan 57 de 57.

## Pasos

### 0. Una sola vez

Necesitas `pwsh` 7, `python` 3.10 o posterior, `git`, `claude` y, para la variante OpenSpec, la CLI `openspec` (está probada con la 2.2.0).

### 1. Preparar las corridas

```powershell
pwsh -File setup.ps1
```

Crea `..\..\liteSpec-bench-corridas\{openspec,litespec}-1\`. Cada carpeta contiene:

- tinydb fijado en v4.9.0;
- las skills de la variante;
- un `CLAUDE.md` que traduce el "flujo de specs" genérico a las skills de esa variante;
- un `.venv` con pytest;
- un commit `bench-base` para medir el diff después.

Las corridas quedan fuera de `brenchmark/` para que el agente no vea los prompts de las etapas siguientes. Para otra repetición, usa `-Repeticion 2`.

### 2. Abrir dos sesiones, una por carpeta

```powershell
cd ..\..\liteSpec-bench-corridas\openspec-1; claude --model sonnet --permission-mode acceptEdits
```

Repite lo mismo en otra pestaña con `litespec-1`.

- Usa **el mismo modelo y el mismo esfuerzo** en las dos. El modelo principal pesa mucho en la cuota.
- Antes de empezar, escribe `/skills` en cada sesión y confirma que aparecen las skills esperadas. Las `openspec-*` globales también aparecen en LiteSpec; `CLAUDE.md` le indica al agente que no las use.
- Aprueba con "siempre" los permisos que se repitan. El tiempo que tarde un permiso en aprobarse puede contarse como tiempo activo; `medir.py` lo informa como "esperas sospechosas".

### 3. Correr cada etapa en las dos sesiones

```powershell
pwsh -File etapa.ps1 1
```

El comando copia el prompt al portapapeles. Pégalo en cada sesión **sin modificarlo**: la primera línea, `ETAPA 1`, marca dónde empieza la etapa al medir.

- Si el agente pregunta, responde. El tiempo que tardas tú no se cuenta, pero sí la cantidad de intervenciones.
- No uses `/clear` ni `/compact` entre etapas: el contexto acumulado forma parte de lo que se compara.
- Cuando las dos sesiones terminen la etapa, evalúala:

```powershell
python evaluar.py ..\..\liteSpec-bench-corridas\openspec-1 --etapa 1
```

Repite el comando para `litespec-1`. Después sigue con `etapa.ps1 2`, `evaluar.py ... --etapa 2`, `etapa.ps1 3` y `evaluar.py ... --etapa 3`.

### 4. Medir y comparar

```powershell
python medir.py ..\..\liteSpec-bench-corridas\openspec-1 ..\..\liteSpec-bench-corridas\litespec-1
```

```powershell
python reporte.py
```

`medir.py` lee los transcripts de `~/.claude/projects/`, incluidos los de los subagentes. `reporte.py` escribe `resultados/REPORTE.md`. Para la calidad de las specs, aplica [rubrica.md](rubrica.md).

## Qué se mide

| Métrica | De dónde sale |
|---|---|
| **Tokens nuevos**: input + escritura de caché + output | Uso de cada respuesta del modelo, sin duplicados, separado en principal y subagentes y por modelo |
| Lectura de caché | Se informa aparte. Siempre es mucho más alta y cuesta mucho menos |
| Tokens ponderados | input×1 + escritura×1,25 + lectura×0,1 + output×5. Aproxima el costo relativo, pero no distingue el precio de cada modelo: mira la tabla por modelo |
| Tiempo activo | Suma de intervalos de la sesión principal, sin contar lo que tardas en escribir ni en contestar preguntas |
| Intervenciones | Mensajes tuyos después del prompt de cada etapa, más las preguntas del agente |
| Tests ocultos | Porcentaje de aprobados al cerrar cada etapa |
| Suite del repo | La original más la que agregó el agente: detecta regresiones |
| Specs | Palabras y tokens aproximados de `openspec/` o `.litespec/`, más los puntos de la rúbrica |
| Diff | Líneas agregadas y borradas respecto de `bench-base` |
| Documentación (etapa 3) | Cambios en `usage.rst` y `changelog.rst` |

## Presupuesto

Ninguna etapa tiene un tope automático. Si una sesión se descontrola, la cortas tú. Corre primero **una repetición** de las dos variantes y mira `REPORTE.md` antes de decidir si haces más. Con una sola corrida la varianza es alta: tómala como una orientación, no como una conclusión.

## Archivos

```
brenchmark/
  README.md            este documento
  etapas/1.md 2.md 3.md prompts, idénticos para las dos variantes
  variantes/           texto del CLAUDE.md de cada corrida
  openspec/ litespec/   plantillas (no se modifican)
  setup.ps1            crea las corridas
  etapa.ps1            copia el prompt de una etapa al portapapeles
  evaluar.py           tests ocultos, suite, diff, specs y documentación
  medir.py             tokens y tiempos desde los transcripts
  reporte.py           genera resultados/REPORTE.md
  rubrica.md           calidad de las specs y prompt para el juez
  resultados/          salida (se crea al evaluar)
..\..\liteSpec-bench-privado\   tests ocultos e implementación de referencia (fuera del repositorio)
..\..\liteSpec-bench-corridas\  carpetas donde trabajan los agentes
```
