# Changelog

English | [Español](CHANGELOG.ES.md)

Notable changes in each LiteSpec version. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [0.1.11] - 2026-12-16

### Added

- The installer tells you when a newer version is published and shows its download link.

### Changed

- Specs record everything the user asks for, including requests made during the work, as numbered requirements. Each step names the ones it covers, and anything left out is reported. They stay short without trimming content.
- Questions that change the result are asked together before work starts; everything else is decided and recorded as an assumption.
- The request is reread before a spec is marked ready and when the whole change is verified.
- Each step records what was done, what was decided and why, what remains and how to continue.
- The installer has its own menus: keys and warnings appear below the list, and they adapt to the window size. They no longer depend on `huh`.
- The Go code is split into packages under `internal/`.

To get the new rules, install again with this executable. Existing specs remain valid.

### Fixed

- Menus always show every option. They used to hide the ones above the cursor, and the agent list started scrolled when some were installed. Only a terminal with too few rows scrolls, and it says how many options are hidden.
- With `--lang`, `--uninstall` shows its message when there is nothing to uninstall.

## [0.1.10] - 2026-12-08

### Added

- Install LiteSpec skills for Pi and DAEX at project and user scope.

### Changed

- DAEX replaces ADE in the installer. Reinstalling migrates legacy project skills to `.daex/skills/`.

## [0.1.9] - 2026-11-29

### Added

- Global install: `litespec init --global` installs the skills for all your projects.
- `litespec init --uninstall` removes LiteSpec from every detected location and keeps the `.litespec/` data.
- The installer reports what it found (global, this project, registered projects) and asks where to install. Agents installed in the other scope are tagged `[global]` or `[in project]`.
- Installations are recorded in `~/.litespec/installs.json`.

### Changed

- One mode only: the installer no longer asks for a mode or delegation. Every run reinstalls from scratch and removes old `litespec-*` profiles.
- Skills run the tests for each step and the full suite once at the end. The spec is updated once per step.
- Benchmark rerun with Sonnet and Opus against OpenSpec. On Sonnet: −15% cost, −12% time, −60% spec text.

### Removed

- Adaptive mode and delegation to smaller models.

## [0.1.8] - 2026-11-29

### Added

- The installer explains when Adaptive saves money: only when the parent model costs more than the workers.

### Changed

- Adaptive rules applied in propose and apply.

## [0.1.7] - 2026-11-28

### Added

- First benchmark against OpenSpec (Sonnet, 57 hidden tests). Adaptive: −16% cost, −17% tokens.

## [0.1.6] - 2026-11-28

### Changed

- Shared rules split: `steps.md` loads only when writing or revising steps, so specifications are lighter.
- README: per-client defaults for the Adaptive executor (Gemini CLI, Antigravity, Copilot, Codex, Claude Code).

## [0.1.5] - 2026-11-27

### Changed

- Adaptive uses an Easy/Medium/Hard scale with a single executor (`litespec-executor`) for Easy and Medium steps.
- "Auto mode" renamed to "delegation", simpler and more generic.
- New installer default models.

## [0.1.2] - 2026-11-26

Not published as a GitHub Release.

### Added

- Install for several agents at once (bilingual multi-select), a final `.gitignore` question and a version numbering policy.

## [0.1.1] - 2026-11-26

Not published as a GitHub Release.

### Added

- Go installer with embedded skills, a bilingual menu and arrow-key navigation. It replaces the scripts.
- Release packages for Windows, macOS and Linux (x64, ARM64).
- Verification step, a separate archive and more supported agents.
- Experimental Adaptive mode: the parent plans and delegates Easy steps to a smaller model.
- Optional lock to keep a single active SPEC (`.litespec/serial/`).
