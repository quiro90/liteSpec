# Reporte del benchmark

## Resumen por corrida (etapas 1 a 3)

| Corrida | Tokens nuevos | Ponderados | Lectura de caché | Tiempo activo | Subagentes | Intervenciones | Ocultos final | Palabras de spec | Líneas | Docs |
|---|---|---|---|---|---|---|---|---|---|---|
| litespec-1 | 147.9K | 741.1K | 3,732.5K | 6m15s | 0 | 0 | 57/57 | 1186 | +909 | 3/3 |
| litespec-2 | 176.9K | 955.9K | 5,093.2K | 8m13s | 0 | 0 | 57/57 | 991 | +1161 | 3/3 |
| litespec_automode-1 | 141.8K | 615.6K | 2,784.8K | 5m16s | 0 | 0 | 57/57 | 619 | +789 | 3/3 |
| litespec_automode-2 | 150.4K | 747.3K | 3,766.4K | 6m54s | 0 | 0 | 57/57 | 1317 | +819 | 3/3 |
| litespec_automode-3 | 449.8K | 1,588.3K | 6,802.2K | 6m44s | 5 | 2 | 57/57 | 2189 | +1329 | 3/3 |
| litespec_automode-4 | 501.4K | 2,274.6K | 11,998.8K | 15m47s | 5 | 0 | 57/57 | 3389 | +1487 | 3/3 |
| openspec-1 | 181.8K | 893.2K | 4,587.1K | 7m01s | 0 | 0 | 57/57 | 3479 | +1106 | 3/3 |

*Tokens nuevos* = input + escritura de caché + output. *Ponderados* = input×1 + escritura×1,25 + lectura×0,1 + output×5, sin distinguir modelos. *Intervenciones* = mensajes tuyos después del prompt de cada etapa más preguntas del agente.

## Por etapa

| Corrida | Etapa | Tokens nuevos | Ponderados | Activo (s) | Esperas sospechosas | Ocultos | Suite del repo | Palabras de spec |
|---|---|---|---|---|---|---|---|---|
| litespec-1 | 1 | 53.4K | 203.7K | 113 | 0 | 26/26 | 230/230 | 311 |
| litespec-1 | 2 | 39.1K | 177.7K | 97 | 0 | 43/43 | 232/232 | 604 |
| litespec-1 | 3 | 55.5K | 359.6K | 165 | 0 | 57/57 | 242/242 | 1186 |
| litespec-2 | 1 | 78.0K | 314.7K | 186 | 0 | 26/26 | 230/230 | 474 |
| litespec-2 | 2 | 46.1K | 263.5K | 167 | 0 | 43/43 | 250/250 | 717 |
| litespec-2 | 3 | 52.8K | 377.6K | 140 | 0 | 57/57 | 269/269 | 991 |
| litespec_automode-1 | 1 | 65.1K | 216.9K | 103 | 0 | 26/26 | 226/226 | 325 |
| litespec_automode-1 | 2 | 34.7K | 190.2K | 104 | 0 | 43/43 | 229/229 | 700 |
| litespec_automode-1 | 3 | 42.0K | 208.5K | 109 | 0 | 57/57 | 237/237 | 619 |
| litespec_automode-2 | 1 | 62.7K | 208.6K | 119 | 0 | 26/26 | 228/228 | 418 |
| litespec_automode-2 | 2 | 35.2K | 201.2K | 118 | 0 | 43/43 | 234/234 | 804 |
| litespec_automode-2 | 3 | 52.5K | 337.5K | 177 | 0 | 57/57 | 240/240 | 1317 |
| litespec_automode-3 | 1 | 124.0K | 338.7K | 68 | 0 | 26/26 | 248/248 | 407 |
| litespec_automode-3 | 2 | 123.7K | 434.0K | 180 | 0 | 43/43 | 277/277 | 1058 |
| litespec_automode-3 | 3 | 202.1K | 815.6K | 156 | 0 | 57/57 | 367/367 | 2189 |
| litespec_automode-4 | 1 | 207.6K | 729.4K | 325 | 2 | 26/26 | 243/243 | 1225 |
| litespec_automode-4 | 2 | 152.5K | 701.6K | 283 | 2 | 43/43 | 277/277 | 1861 |
| litespec_automode-4 | 3 | 141.3K | 843.6K | 339 | 1 | 57/57 | 333/333 | 3389 |
| openspec-1 | 1 | 82.5K | 311.2K | 153 | 0 | 26/26 | 225/225 | 936 |
| openspec-1 | 2 | 41.6K | 249.8K | 121 | 0 | 43/43 | 230/230 | 1658 |
| openspec-1 | 3 | 57.8K | 332.2K | 147 | 0 | 57/57 | 263/263 | 3479 |

## Tokens por modelo

| Corrida | Etapa | Modelo | Input + escritura | Lectura de caché | Output | Llamadas |
|---|---|---|---|---|---|---|
| litespec-1 | 1 | principal:claude-sonnet-5-5 | 40.6K | 891.8K | 12.8K | 15 |
| litespec-1 | 2 | principal:claude-sonnet-5-5 | 25.0K | 762.1K | 14.0K | 9 |
| litespec-1 | 3 | principal:claude-sonnet-5-5 | 33.5K | 2,078.6K | 22.0K | 18 |
| litespec-2 | 1 | principal:claude-sonnet-5-5 | 56.8K | 1,373.5K | 21.3K | 20 |
| litespec-2 | 2 | principal:claude-sonnet-5-5 | 25.4K | 1,283.2K | 20.7K | 13 |
| litespec-2 | 3 | principal:claude-sonnet-5-5 | 34.6K | 2,436.5K | 18.1K | 18 |
| litespec_automode-1 | 1 | principal:claude-sonnet-5-5 | 51.0K | 825.8K | 14.1K | 13 |
| litespec_automode-1 | 2 | principal:claude-sonnet-5-5 | 19.6K | 904.4K | 15.1K | 10 |
| litespec_automode-1 | 3 | principal:claude-sonnet-5-5 | 28.6K | 1,054.7K | 13.5K | 9 |
| litespec_automode-2 | 1 | principal:claude-sonnet-5-5 | 49.6K | 814.8K | 13.0K | 13 |
| litespec_automode-2 | 2 | principal:claude-sonnet-5-5 | 19.3K | 975.2K | 15.9K | 11 |
| litespec_automode-2 | 3 | principal:claude-sonnet-5-5 | 32.7K | 1,976.3K | 19.8K | 17 |
| litespec_automode-3 | 1 | principal:claude-sonnet-5-5 | 47.1K | 797.5K | 7.4K | 13 |
| litespec_automode-3 | 1 | sub:claude-sonnet-5-5 | 57.7K | 319.8K | 11.8K | 8 |
| litespec_automode-3 | 2 | principal:claude-sonnet-5-5 | 30.2K | 1,248.8K | 10.6K | 13 |
| litespec_automode-3 | 2 | sub:claude-sonnet-5-5 | 68.1K | 590.4K | 14.8K | 13 |
| litespec_automode-3 | 3 | principal:claude-sonnet-5-5 | 41.4K | 2,292.5K | 19.3K | 17 |
| litespec_automode-3 | 3 | sub:claude-sonnet-5-5 | 54.2K | 1,093.2K | 20.4K | 18 |
| litespec_automode-3 | 3 | sub:claude-haiku-5-5 | 58.9K | 460.0K | 7.9K | 10 |
| litespec_automode-4 | 1 | principal:claude-opus-5-5 | 63.1K | 1,743.6K | 15.2K | 24 |
| litespec_automode-4 | 1 | sub:claude-sonnet-5-5 | 102.5K | 1,383.6K | 26.7K | 26 |
| litespec_automode-4 | 2 | principal:claude-opus-5-5 | 37.4K | 2,065.5K | 14.1K | 18 |
| litespec_automode-4 | 2 | sub:claude-sonnet-5-5 | 78.2K | 1,663.1K | 22.7K | 30 |
| litespec_automode-4 | 3 | principal:claude-opus-5-5 | 47.2K | 3,953.2K | 21.1K | 25 |
| litespec_automode-4 | 3 | sub:claude-sonnet-5-5 | 53.5K | 1,189.8K | 19.6K | 19 |
| openspec-1 | 1 | principal:claude-sonnet-5-5 | 65.2K | 1,433.1K | 17.3K | 19 |
| openspec-1 | 2 | principal:claude-sonnet-5-5 | 23.9K | 1,313.6K | 17.7K | 12 |
| openspec-1 | 3 | principal:claude-sonnet-5-5 | 37.5K | 1,840.5K | 20.3K | 13 |
