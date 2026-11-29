# Reporte del benchmark

## Resumen por corrida (etapas 1 a 3)

| Corrida | Tokens nuevos | Ponderados | Lectura de caché | Tiempo activo | Subagentes | Intervenciones | Ocultos final | Palabras de spec | Líneas | Docs |
|---|---|---|---|---|---|---|---|---|---|---|
| litespec-1 | 147.9K | 741.1K | 3,732.5K | 6m15s | 0 | 0 | 57/57 | 1186 | +909 | 3/3 |
| litespec-2 | 176.9K | 955.9K | 5,093.2K | 8m13s | 0 | 0 | 57/57 | 991 | +1161 | 3/3 |
| litespec-3 | 238.7K | 1,320.0K | 7,223.7K | 11m25s | 0 | 0 | 57/57 | 2675 | +1710 | 3/3 |
| litespec-4 | 141.8K | 615.6K | 2,784.8K | 5m16s | 0 | 0 | 57/57 | 619 | +789 | 3/3 |
| litespec-5 | 150.4K | 747.3K | 3,766.4K | 6m54s | 0 | 0 | 57/57 | 1317 | +819 | 3/3 |
| litespec-6 | 141.4K | 701.5K | 3,474.8K | 5m55s | 0 | 0 | 57/57 | 1384 | +761 | 3/3 |
| litespec-7 | 145.3K | 705.5K | 3,575.8K | 5m31s | 0 | 0 | 57/57 | 1010 | +828 | 3/3 |
| litespec-8 | 236.4K | 1,380.4K | 7,990.4K | 10m54s | 0 | 0 | 57/57 | 2885 | +1266 | 3/3 |
| openspec-1 | 181.8K | 893.2K | 4,587.1K | 7m01s | 0 | 0 | 57/57 | 3479 | +1106 | 3/3 |
| openspec-2 | 231.1K | 1,291.5K | 7,455.1K | 10m18s | 0 | 0 | 57/57 | 5160 | +1638 | 3/3 |
| openspec-3 | 166.1K | 748.0K | 3,486.9K | 6m00s | 0 | 0 | 57/57 | 2441 | +863 | 3/3 |
| openspec-4 | 270.3K | 1,436.1K | 7,950.5K | 12m50s | 0 | 0 | 57/57 | 5857 | +2056 | 3/3 |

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
| litespec-3 | 1 | 76.9K | 324.4K | 178 | 0 | 26/26 | 271/271 | 658 |
| litespec-3 | 2 | 76.7K | 375.7K | 237 | 0 | 43/43 | 340/340 | 1383 |
| litespec-3 | 3 | 85.1K | 620.0K | 270 | 0 | 57/57 | 439/439 | 2675 |
| litespec-4 | 1 | 65.1K | 216.9K | 103 | 0 | 26/26 | 226/226 | 325 |
| litespec-4 | 2 | 34.7K | 190.2K | 104 | 0 | 43/43 | 229/229 | 700 |
| litespec-4 | 3 | 42.0K | 208.5K | 109 | 0 | 57/57 | 237/237 | 619 |
| litespec-5 | 1 | 62.7K | 208.6K | 119 | 0 | 26/26 | 228/228 | 418 |
| litespec-5 | 2 | 35.2K | 201.2K | 118 | 0 | 43/43 | 234/234 | 804 |
| litespec-5 | 3 | 52.5K | 337.5K | 177 | 0 | 57/57 | 240/240 | 1317 |
| litespec-6 | 1 | 61.1K | 214.8K | 104 | 0 | 26/26 | 226/226 | 437 |
| litespec-6 | 2 | 31.4K | 177.5K | 101 | 0 | 43/43 | 231/231 | 676 |
| litespec-6 | 3 | 48.8K | 309.2K | 150 | 0 | 57/57 | 255/255 | 1384 |
| litespec-7 | 1 | 51.4K | 152.6K | 69 | 0 | 24/26 | 226/226 | 377 |
| litespec-7 | 2 | 36.8K | 222.5K | 114 | 0 | 39/43 | 233/233 | 707 |
| litespec-7 | 3 | 57.1K | 330.5K | 148 | 0 | 57/57 | 245/245 | 1010 |
| litespec-8 | 1 | 78.0K | 300.3K | 171 | 0 | 26/26 | 226/226 | 877 |
| litespec-8 | 2 | 75.2K | 477.3K | 227 | 0 | 43/43 | 233/233 | 1543 |
| litespec-8 | 3 | 83.2K | 602.8K | 256 | 0 | 57/57 | 238/238 | 2885 |
| openspec-1 | 1 | 82.5K | 311.2K | 153 | 0 | 26/26 | 225/225 | 936 |
| openspec-1 | 2 | 41.6K | 249.8K | 121 | 0 | 43/43 | 230/230 | 1658 |
| openspec-1 | 3 | 57.8K | 332.2K | 147 | 0 | 57/57 | 263/263 | 3479 |
| openspec-2 | 1 | 94.6K | 361.9K | 198 | 0 | 26/26 | 269/269 | 1705 |
| openspec-2 | 2 | 54.4K | 320.8K | 181 | 0 | 43/43 | 303/303 | 2430 |
| openspec-2 | 3 | 82.1K | 608.8K | 239 | 0 | 57/57 | 376/376 | 5160 |
| openspec-3 | 1 | 67.5K | 228.5K | 104 | 0 | 26/26 | 225/225 | 574 |
| openspec-3 | 2 | 39.7K | 205.6K | 109 | 0 | 43/43 | 228/228 | 1108 |
| openspec-3 | 3 | 58.9K | 313.9K | 147 | 0 | 57/57 | 237/237 | 2441 |
| openspec-4 | 1 | 102.1K | 385.4K | 249 | 0 | 26/26 | 272/272 | 1916 |
| openspec-4 | 2 | 75.2K | 438.0K | 231 | 0 | 43/43 | 310/310 | 2710 |
| openspec-4 | 3 | 93.0K | 612.7K | 290 | 0 | 57/57 | 361/361 | 5857 |

## Tokens por modelo

| Corrida | Etapa | Modelo | Input + escritura | Lectura de caché | Output | Llamadas |
|---|---|---|---|---|---|---|
| litespec-1 | 1 | principal:claude-sonnet-5-5 | 40.6K | 891.8K | 12.8K | 15 |
| litespec-1 | 2 | principal:claude-sonnet-5-5 | 25.0K | 762.1K | 14.0K | 9 |
| litespec-1 | 3 | principal:claude-sonnet-5-5 | 33.5K | 2,078.6K | 22.0K | 18 |
| litespec-2 | 1 | principal:claude-sonnet-5-5 | 56.8K | 1,373.5K | 21.3K | 20 |
| litespec-2 | 2 | principal:claude-sonnet-5-5 | 25.4K | 1,283.2K | 20.7K | 13 |
| litespec-2 | 3 | principal:claude-sonnet-5-5 | 34.6K | 2,436.5K | 18.1K | 18 |
| litespec-3 | 1 | principal:claude-opus-5-5 | 57.4K | 1,551.0K | 19.5K | 22 |
| litespec-3 | 2 | principal:claude-opus-5-5 | 46.5K | 1,664.8K | 30.2K | 15 |
| litespec-3 | 3 | principal:claude-opus-5-5 | 55.0K | 4,007.9K | 30.1K | 24 |
| litespec-4 | 1 | principal:claude-sonnet-5-5 | 51.0K | 825.8K | 14.1K | 13 |
| litespec-4 | 2 | principal:claude-sonnet-5-5 | 19.6K | 904.4K | 15.1K | 10 |
| litespec-4 | 3 | principal:claude-sonnet-5-5 | 28.6K | 1,054.7K | 13.5K | 9 |
| litespec-5 | 1 | principal:claude-sonnet-5-5 | 49.6K | 814.8K | 13.0K | 13 |
| litespec-5 | 2 | principal:claude-sonnet-5-5 | 19.3K | 975.2K | 15.9K | 11 |
| litespec-5 | 3 | principal:claude-sonnet-5-5 | 32.7K | 1,976.3K | 19.8K | 17 |
| litespec-6 | 1 | principal:claude-sonnet-5-5 | 47.3K | 864.2K | 13.8K | 14 |
| litespec-6 | 2 | principal:claude-sonnet-5-5 | 17.4K | 855.5K | 14.0K | 10 |
| litespec-6 | 3 | principal:claude-sonnet-5-5 | 29.4K | 1,755.1K | 19.4K | 16 |
| litespec-7 | 1 | principal:claude-sonnet-5-5 | 42.2K | 537.1K | 9.2K | 9 |
| litespec-7 | 2 | principal:claude-sonnet-5-5 | 20.2K | 1,142.5K | 16.6K | 14 |
| litespec-7 | 3 | principal:claude-sonnet-5-5 | 38.6K | 1,896.3K | 18.5K | 16 |
| litespec-8 | 1 | principal:claude-opus-5-5 | 59.2K | 1,320.9K | 18.8K | 19 |
| litespec-8 | 2 | principal:claude-opus-5-5 | 47.2K | 2,784.3K | 28.0K | 24 |
| litespec-8 | 3 | principal:claude-opus-5-5 | 53.8K | 3,885.2K | 29.4K | 23 |
| openspec-1 | 1 | principal:claude-sonnet-5-5 | 65.2K | 1,433.1K | 17.3K | 19 |
| openspec-1 | 2 | principal:claude-sonnet-5-5 | 23.9K | 1,313.6K | 17.7K | 12 |
| openspec-1 | 3 | principal:claude-sonnet-5-5 | 37.5K | 1,840.5K | 20.3K | 13 |
| openspec-2 | 1 | principal:claude-opus-5-5 | 74.0K | 1,664.4K | 20.6K | 20 |
| openspec-2 | 2 | principal:claude-opus-5-5 | 32.6K | 1,711.2K | 21.8K | 14 |
| openspec-2 | 3 | principal:claude-opus-5-5 | 55.9K | 4,079.5K | 26.2K | 24 |
| openspec-3 | 1 | principal:claude-sonnet-5-5 | 52.6K | 879.4K | 15.0K | 13 |
| openspec-3 | 2 | principal:claude-sonnet-5-5 | 23.1K | 940.0K | 16.5K | 10 |
| openspec-3 | 3 | principal:claude-sonnet-5-5 | 39.3K | 1,667.4K | 19.6K | 13 |
| openspec-4 | 1 | principal:claude-opus-5-5 | 77.3K | 1,644.9K | 24.9K | 20 |
| openspec-4 | 2 | principal:claude-opus-5-5 | 48.8K | 2,449.2K | 26.4K | 18 |
| openspec-4 | 3 | principal:claude-opus-5-5 | 63.4K | 3,856.4K | 29.6K | 20 |
