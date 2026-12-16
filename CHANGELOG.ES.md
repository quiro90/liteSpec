# Changelog

[English](CHANGELOG.md) | Español

Cambios destacados de cada versión de LiteSpec. El formato sigue [Keep a Changelog](https://keepachangelog.com/es-ES/1.1.0/).

## [0.1.11] - 2026-12-16

### Agregado

- El instalador avisa cuando hay una versión más reciente publicada y muestra el enlace de descarga.

### Cambiado

- Las specs registran todo lo que pide el usuario, también durante el trabajo, como requisitos numerados. Cada paso indica cuáles cubre y, si algo queda fuera, se avisa. Siguen siendo breves, pero sin recortar contenido.
- Las preguntas que cambian el resultado se hacen juntas antes de empezar; lo demás se decide y se anota como supuesto.
- El pedido se relee antes de dar la spec por lista y al verificar el cambio completo.
- Cada paso deja anotado qué se hizo, qué se decidió y por qué, qué falta y cómo seguir.
- Los menús del instalador son propios: muestran las teclas y los avisos debajo de la lista y se adaptan al tamaño de la ventana. Ya no dependen de `huh`.
- El código Go está separado en paquetes dentro de `internal/`.

Para recibir las reglas nuevas, vuelve a instalar con este ejecutable. Las specs existentes siguen siendo válidas.

### Corregido

- Los menús muestran siempre todas las opciones. Antes ocultaban las que quedaban por encima del cursor, y la lista de agentes empezaba desplazada si había alguno instalado. Solo se desplaza en un terminal con muy pocas filas, y entonces indica cuántas opciones quedan ocultas.
- Con `--lang`, `--uninstall` muestra su mensaje cuando no hay nada para desinstalar.

## [0.1.10] - 2026-12-08

### Agregado

- Instalación de las skills de LiteSpec para Pi y DAEX por proyecto y a nivel de usuario.

### Cambiado

- DAEX reemplaza a ADE en el instalador. Al reinstalar se migran las skills de LiteSpec del proyecto a `.daex/skills/`.

## [0.1.9] - 2026-11-29

### Agregado

- Instalación global: `litespec init --global` instala las skills para todos tus proyectos.
- `litespec init --uninstall` quita LiteSpec de todas las ubicaciones detectadas y conserva los datos de `.litespec/`.
- El instalador informa lo que encontró (global, este proyecto, proyectos registrados) y pregunta dónde instalar. Los agentes instalados en el otro ámbito se marcan `[global]` o `[en proyecto]`.
- Las instalaciones se registran en `~/.litespec/installs.json`.

### Cambiado

- Un solo modo: el instalador ya no pregunta modo ni delegación. Cada ejecución reinstala desde cero y borra los perfiles viejos `litespec-*`.
- Las skills corren los tests de cada paso y la suite completa una vez al final. La spec se actualiza una vez por paso.
- Benchmark nuevo con Sonnet y Opus frente a OpenSpec. En Sonnet: −15% costo, −12% tiempo, −60% texto de spec.

### Eliminado

- Modo Adaptive y delegación a modelos menores.

## [0.1.8] - 2026-11-29

### Agregado

- El instalador explica cuándo ahorra Adaptive: solo si el modelo principal es más caro que los ejecutores.

### Cambiado

- Reglas de Adaptive aplicadas en propose y apply.

## [0.1.7] - 2026-11-28

### Agregado

- Primer benchmark frente a OpenSpec (Sonnet, 57 tests ocultos). Adaptive: −16% costo, −17% tokens.

## [0.1.6] - 2026-11-28

### Cambiado

- Reglas compartidas divididas: `steps.md` se carga solo al escribir o revisar pasos, así las especificaciones quedan más livianas.
- README: valores por defecto del ejecutor Adaptive por cliente (Gemini CLI, Antigravity, Copilot, Codex, Claude Code).

## [0.1.5] - 2026-11-27

### Cambiado

- Adaptive usa una escala Easy/Medium/Hard con un único ejecutor (`litespec-executor`) para los pasos Easy y Medium.
- "Modo auto" pasa a llamarse "delegación", más simple y genérico.
- Nuevos modelos por defecto en el instalador.

## [0.1.2] - 2026-11-26

No publicada como Release de GitHub.

### Agregado

- Instalación para varios agentes a la vez (selección múltiple bilingüe), pregunta final de `.gitignore` y política de numeración de versiones.

## [0.1.1] - 2026-11-26

No publicada como Release de GitHub.

### Agregado

- Instalador en Go con skills embebidas, menú bilingüe y navegación con flechas. Reemplaza los scripts.
- Paquetes para Windows, macOS y Linux (x64, ARM64).
- Paso de verificación, archivo separado y más agentes soportados.
- Modo Adaptive experimental: el principal planifica y delega los pasos Easy a un modelo menor.
- Bloqueo opcional de un solo SPEC activo (`.litespec/serial/`).
