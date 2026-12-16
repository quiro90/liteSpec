# LiteSpec

[English](README.md) | Español

**Desarrollo organizado con agentes de IA.** LiteSpec es un conjunto de skills para acordar un cambio con tu agente, dividirlo en pasos pequeños y comprobar cada resultado. Las decisiones, el avance y las verificaciones quedan en el proyecto.

Por ejemplo, podés cerrar la sesión a mitad de un cambio de índices y retomarlo mañana con otro agente. El agente lee el acuerdo en `spec.md`, compara el código con el primer paso pendiente y continúa desde ahí. Si cambia un requisito, revisa los pasos afectados y conserva el trabajo que sigue siendo válido. Al cerrar el cambio, actualiza las notas de los temas que cambiaron.

> **Experimental.** LiteSpec en su conjunto es experimental: el flujo y el instalador pueden cambiar entre versiones y no están validados en todos los clientes. Revisa las specs, los cambios y las comprobaciones que produzca el agente antes de confiar en ellos.

## Flujo

Cada paso tiene un resultado comprobable. La spec registra dónde retomar el trabajo en una sesión posterior.

1. **Explore:** inspeccionar lo relevante, registrar todo lo pedido como requisitos, preguntar lo que cambie el resultado y confirmar objetivo y alcance.
2. **Propose:** preparar `spec.md` como índice y pasos con contexto, tareas y comprobaciones, y revisar que ningún requisito quede sin paso. Un cambio pequeño puede usar un solo archivo.
3. **Apply:** ejecutar los pasos autorizados, revisar, realizar las comprobaciones requeridas e informar pendientes o preparación para Archive.
4. **Archive:** conciliar el mismo spec y las notas existentes con las decisiones finales, verificar consistencia y archivar. Se invoca por separado después de Apply.

Todo lo generado vive en `.litespec/`: cambios activos en `specs/<spec-name>/` (spec.md y pasos), notas temáticas en `docs/` con `index.md` compatible con Obsidian, e historial en `archived/`.

**Modify (durante un cambio activo):** usa `litespec-modify` cuando cambien decisiones o archivos relevantes. Apply también atiende estas revisiones al detectarlas: actualiza solo las especificaciones y pasos afectados, reabre comprobaciones invalidadas y pregunta únicamente por decisiones pendientes. Conserva acuerdos válidos y progreso no afectado; un cambio archivado requiere otro nuevo enlazado.

La documentación permanece en el proyecto, en `.litespec/docs/`; compatibilidad con Obsidian no selecciona un vault externo. Cada paso terminado registra una línea breve `Docs:` (tema destino y hechos durables, o `none`) mientras el trabajo está fresco; Archive consolida esas líneas en notas temáticas pequeñas una sola vez, sin releer todo el cambio. Actualizar la documentación viva pasa a ser tarea de un paso solo si el usuario lo pide u otro trabajo la necesita antes del cierre. El cierre verifica la documentación requerida y los enlaces afectados, e informa las rutas de documentación y archivo. Si no hace falta actualizar documentación, se registra el motivo sin crear notas vacías. Si falta documentación requerida, no se cierra.

Cada `spec.md` registra una política de continuidad (`preserve`, `extend`, `replace` o `new`) y compatibilidad (`required`, `breaking-approved` o `not-applicable`), con una frase que delimita qué conservar, sustituir o migrar. Sirve para código, documentos y otros materiales; las etiquetas no autorizan eliminaciones por sí solas. Se guarda una sola vez, sin repetirla en cada paso.

Antes de archivar se comprueban tareas, aceptación, integración, compatibilidad y documentación. También se exige autorización explícita de archivo, que puede estar concedida previamente; autorizar implementar no basta. Si falta algo, se informa y queda en `spec.md` como `pending-verification` o `pending-confirmation`, con el pendiente y la próxima acción para retomar en otra sesión.

**Verify (opcional):** usa `litespec-verify` para tareas seleccionadas, un paso o todo el cambio activo. Registra evidencia y comprobaciones pendientes sin implementar correcciones ni archivar; Apply sigue verificando su propio trabajo. Usa `litespec-archive` para documentación y cierre; la implementación pendiente impide archivar y se informa sin ejecutarla. Las entregas documentales explícitas siguen en Apply; la consolidación de notas corresponde a Archive.

**Un solo SPEC activo por proyecto (opcional).** Crea el directorio `.litespec/serial/` antes de iniciar sesiones en esa copia del proyecto. La primera sesión adquiere el turno durante su invocación. Si hay competencia, la otra sesión informa y cede. Cuando esa sesión devuelve el control, otra sesión puede retomar el SPEC activo. Para abrir uno nuevo hay que archivar el anterior. Tras una interrupción, consulta la nota de propietario y confirma que esa sesión se detuvo antes de retirar manualmente `.litespec/serial/busy/`. Para desactivar la opción, quita el directorio serial vacío cuando no haya actividad.

## Instalar

Descarga el paquete de tu sistema y arquitectura desde [GitHub Releases](https://github.com/quiro90/liteSpec/releases), extráelo una vez y guarda el ejecutable donde te resulte cómodo. En los nombres de descarga, `darwin` corresponde a macOS, `amd64` a x64 y `arm64` a ARM64 (incluido Apple Silicon). El binario trae todas las skills y funciona sin conexión. Para usarlo no hace falta instalar Go, Node ni Python.

Para instalar en un proyecto, copia el ejecutable extraído a la raíz del proyecto y abre allí una terminal. Para una instalación global, puedes abrir la terminal en la carpeta donde lo extrajiste.

**Windows (PowerShell)**

```powershell
.\litespec.exe
```

**macOS y Linux**

```bash
./litespec
```

El instalador abre el menú. Elige el idioma, el alcance y los agentes. En la lista de agentes, usa ↑ y ↓ para moverte, **Espacio** para marcar o desmarcar, **Enter** para confirmar y **Esc** para cancelar.

**Opciones de línea de comandos.** Si agregas la carpeta del ejecutable al `PATH`, puedes invocarlo como `litespec`. El subcomando `init` admite `--project "ruta al proyecto"`, `--global` y `--uninstall`. Con `--lang es` o `--lang en` se omite la elección de idioma. Con entrada redirigida o `--plain`, escribe un número o varios separados por comas, como `1,2,4`. Usa `litespec --version` para consultar la versión.

**Versiones nuevas.** Cuando hay una versión más reciente publicada, el instalador avisa y muestra el enlace de descarga; nunca se actualiza solo. Para saberlo, lee el número de la última versión en la página de GitHub Releases de este repositorio. Sin conexión sigue como siempre, y con la salida redirigida no consulta nada.

Después del idioma, el instalador informa lo que encontró: la instalación global, la de este proyecto y cuántos proyectos hay registrados. Luego pregunta dónde instalar:

- **Solo este proyecto:** las skills van a las carpetas del proyecto de la tabla.
- **Para todos mis proyectos (usuario):** las skills van a las carpetas de usuario de cada agente dentro de tu home (`~`).
- **Desinstalar de todos los lugares detectados:** aparece solo si se encontró algo. Quita LiteSpec de las carpetas globales y de cada proyecto registrado, y conserva los datos de `.litespec/` de cada proyecto y tus demás skills.

Con `--project` o `--global` se omite esta pregunta. En el menú de agentes vienen marcados los ya instalados en el alcance elegido, y los instalados en el otro alcance llevan la etiqueta `[global]` o `[en el proyecto]`. Los dos alcances pueden convivir; si están ambos, el agente puede ver las dos copias.

Cada ejecución reinstala desde cero: borra las carpetas de LiteSpec (`litespec-*`) de cada agente elegido y escribe las nuevas. También quita los perfiles de subagente `litespec-*` que hayan dejado versiones anteriores. Desmarcar un agente instalado lo desinstala. Se conservan las demás skills, los demás perfiles y `.litespec/`.

Cada instalación queda registrada en `~/.litespec/installs.json` (alcance, ruta, agentes y versión). Ese registro es el que permite que la opción de desinstalar encuentre tus proyectos; si un proyecto registrado ya no existe, se avisa y se quita del registro.

Puedes instalar LiteSpec para varios agentes en una sola pasada:

| Agente | Proyecto | Global (`~/`) |
|---|---|---|
| [Codex](https://learn.chatgpt.com/docs/build-skills) | `.agents/skills/` | `.agents/skills/` |
| [Claude Code](https://code.claude.com/docs/en/skills) | `.claude/skills/` | `.claude/skills/` |
| [GitHub Copilot](https://code.visualstudio.com/docs/agent-customization/agent-skills) | `.github/skills/` | `.copilot/skills/` |
| [Cursor](https://cursor.com/docs/skills) | `.cursor/skills/` | `.cursor/skills/` |
| [OpenCode](https://opencode.ai/docs/skills/) | `.opencode/skills/` | `.config/opencode/skills/` |
| [Qoder CLI](https://docs.qoder.com/cli/Skills) | `.qoder/skills/` | `.qoder/skills/` |
| [Gemini CLI](https://geminicli.com/docs/cli/skills/) | `.gemini/skills/` | `.gemini/skills/` |
| [Antigravity (App / CLI)](https://antigravity.google/docs/skills) | `.agents/skills/` | `.gemini/config/skills/` |
| [Qwen Code](https://qwenlm.github.io/qwen-code-docs/en/users/features/skills/) | `.qwen/skills/` | `.qwen/skills/` |
| [Cline](https://docs.cline.bot/customization/skills) | `.cline/skills/` | `.cline/skills/` |
| [Devin Local](https://docs.devin.ai/desktop/devin-local/customizations) | `.devin/skills/` | `.agents/skills/` |
| [DAEX](https://github.com/arul28/DAEX/blob/main/apps/desktop/src/shared/agentSkillRoots.ts) | `.daex/skills/` | `.daex/skills/` |
| [Zed Agent](https://zed.dev/docs/ai/skills) | `.agents/skills/` | `.agents/skills/` |
| MiniMax Code | `.minimax/skills/` | `.agents/skills/` |
| [Pi](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/skills.md) | `.pi/skills/` | `.pi/agent/skills/` |

En el proyecto, Codex, Antigravity y Zed comparten `.agents/skills/`; en global, Codex, Devin Local, Zed y MiniMax Code comparten `~/.agents/skills/`. Al reinstalar como DAEX en un proyecto que usaba ADE, las skills de LiteSpec pasan de `.ade/skills/` a `.daex/skills/`. Zed requiere un proyecto de confianza. Para agentes externos dentro de Zed, elige su propia opción del instalador.

Se copian las seis skills y las reglas compartidas. LICENSE permanece en la raíz del repositorio. Las reglas se cargan por necesidad: `protocol.md` para todas las skills, `specification.md` al definir especificaciones, `steps.md` al escribir o revisar pasos, `revision.md` al ajustar cambios, `verification.md` al comprobar resultados, `documentation.md` al consolidar notas y `closure.md` al archivar. `serial.md` se lee solo si existe `.litespec/serial/`. No se lee toda la carpeta por defecto. Los enlaces o conflictos entre archivos y carpetas en el destino detienen la instalación antes del reemplazo.

En un proyecto, el instalador crea `.litespec/` vacía si no existe y conserva su contenido si ya existe. Una instalación global no la crea: el agente la crea en cada proyecto al empezar a trabajar. El agente crea `specs/`, `docs/` y `archived/` según se necesiten al trabajar; el impacto documental siempre se evalúa antes de cerrar.

En instalaciones por proyecto, si ya existe un `.gitignore`, al terminar la instalación verás una sola pregunta para excluir las skills de LiteSpec que acabas de instalar. Si el ejecutable está en la raíz del proyecto, puedes excluir solo las skills, solo el ejecutable o ambos. Enter conserva el archivo. Se mantienen las reglas existentes y el estado de los archivos ya versionados. Puedes reutilizar el mismo binario en otros proyectos.

Abre una nueva sesión del agente y pide: **«Usa litespec-explore para [tu cambio]»**. Después continúa con `litespec-propose` y `litespec-apply`; puedes pedir un paso concreto o todos los pendientes. Finaliza con `litespec-archive`. Un pedido explícito y claro puede resolver Explore sin otra confirmación; las preguntas materiales pendientes requieren respuesta. Confirmar solo el alcance no autoriza la implementación.

## Benchmark

En una tarea sobre tinydb, el requisito de los índices cambió a mitad de la implementación. LiteSpec v0.1.9 y [OpenSpec](https://github.com/Fission-AI/OpenSpec), que lo inspiró, adaptaron el código y pasaron los 57 tests ocultos al finalizar. Las tablas muestran cuánto texto de especificación, tiempo y costo requirió cada herramienta.

| Con Sonnet | OpenSpec | LiteSpec |
|---|---|---|
| Tests ocultos | 57/57 | 57/57 |
| Tiempo | 6m30s | **5m43s (−12 %)** |
| Costo (USD) | 1,42 | **1,20 (−15 %)** |
| Texto de spec (palabras) | 2.960 | **1.197 (−60 %)** |
| Tokens nuevos | 174K | **143K (−18 %)** |

| Con Opus | OpenSpec | LiteSpec |
|---|---|---|
| Tests ocultos | 57/57 | 57/57 |
| Tiempo | 11m34s | **10m54s (−6 %)** |
| Costo (USD) | 4,44 | **4,40 (−1 %)** |
| Texto de spec (palabras) | 5.509 | **2.885 (−48 %)** |
| Tokens nuevos | 251K | **236K (−6 %)** |

[Resultados completos y método](brenchmark/RESULTADOS.md). Es un benchmark simple, de una sola tarea: tómalo como un indicio.

## Compilar y publicar

### Requisitos previos

- Go 1.25 o posterior para compilar desde el código fuente.
- PowerShell 7.3 o posterior (`pwsh`) para generar los paquetes de distribución.

### Compilar para tu sistema

Ejecuta estas comprobaciones desde la raíz del repositorio.

```text
go test ./...
go vet ./...
```

En Windows, ejecuta `go build -o litespec.exe .`. En macOS y Linux, ejecuta `go build -o litespec .`.

Una compilación directa con `go build` usa la versión declarada en `main.go`. El script de empaquetado guarda en el binario la versión indicada con `-Version`. GitHub Actions usa el tag de la versión.

La compilación incluye en el ejecutable estos archivos de `lite.spec.steps/` mediante `go:embed`.

- `lite.spec.steps/litespec-*/SKILL.md` para las definiciones de las skills.
- `lite.spec.steps/litespec-shared/*.md` para las reglas compartidas.

La directiva `go:embed` está en `lite.spec.steps/embed.go`. Si mueves un archivo del paquete fuera de esos patrones, actualízala. Si cambias el nombre de la carpeta, actualiza su importación en `internal/`. Vuelve a compilar después de editar una skill o una regla para que el ejecutable incluya los cambios.

El código está separado por responsabilidad:

| Ruta | Contenido |
|---|---|
| `main.go` | Punto de entrada y versión |
| `internal/cli` | Argumentos, flujo del instalador y aviso de versión nueva |
| `internal/ui` | Mensajes, idiomas y menús |
| `internal/installer` | Agentes admitidos, instalación, desinstalación, detección, registro y `.gitignore` |
| `internal/release` | Última versión publicada en GitHub |

### Empaquetar para distribuir

Desde la raíz del repositorio, ejecuta el comando de empaquetado con `go` en el `PATH`.

```powershell
pwsh -File scripts/package.ps1 -Version v0.1.0
```

El script compila seis binarios con `CGO_ENABLED=0` e incorpora la versión indicada, que puedes consultar con `litespec --version`. Por defecto genera los archivos en `dist/`. Usa `-OutputDirectory` para elegir otra carpeta.

| Plataforma | Arquitecturas | Formato |
|---|---|---|
| Windows | x64, ARM64 | `.zip` |
| macOS | x64, ARM64 | `.tar.gz` |
| Linux | x64, ARM64 | `.tar.gz` |

Cada paquete contiene el ejecutable, `LICENSE` y `THIRD_PARTY_LICENSES.txt`. `SHA256SUMS.txt` contiene las sumas de comprobación de los seis paquetes.

### Publicar una versión

Usa un tag de versión con formato `vX.Y.Z` y un sufijo opcional para versiones preliminares, como `-rc.1`. Créalo en el commit que quieras publicar y súbelo a GitHub.

```bash
git tag v0.1.0
git push origin v0.1.0
```

GitHub Actions ejecuta `go test` y `go vet` en Windows, macOS y Linux. Si pasan todas las comprobaciones, usa el mismo script de empaquetado y sube los paquetes y sus sumas a GitHub Releases. Los tags con un sufijo como `-rc.1` se publican como versiones preliminares.

## Numeración de versiones

LiteSpec usa el formato `vMAYOR.MENOR.PARCHE`.

- **Parche** sube con cambios de interfaz y ajustes pequeños.
- **Menor** sube con cambios medianos en la especificación o cuando el parche ya llegó a `999`.
- **Mayor** sube con un cambio de gran alcance en LiteSpec o cuando la versión menor ya llegó a `999`.

Al subir la versión menor, el parche vuelve a `0` (`v0.1.999` → `v0.2.0`). Al subir la versión mayor, ambos vuelven a `0` (`v0.999.0` → `v1.0.0`).

## Licencia

[MIT](LICENSE) · Copyright (c) 2026 Juan Quiroga. Permite usar, modificar y distribuir, incluido uso comercial, conservando el aviso de autoría y la licencia.

## Support the project

Consider donating if you find it useful:

<a href="https://cafecito.app/juanquiroga"><img src="https://cdn.cafecito.app/imgs/buttons/button_2.png" alt="Invitame un café en cafecito.app"></a> <a href="https://www.paypal.com/ncp/payment/PJXDUSBHSE8DE"><img src="https://www.paypalobjects.com/en_US/i/btn/btn_donateCC_LG.gif" alt="Donate with PayPal"></a>
