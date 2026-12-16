# LiteSpec

English | [Español](README.ES.md)

**Organized development with AI agents.** LiteSpec is a set of skills for agreeing on a change with your agent, breaking it into small steps, and checking each outcome. Decisions, progress, and verification results stay in the project.

For example, you can stop halfway through an indexing change and return tomorrow with another agent. The agent reads the agreement in `spec.md`, compares the code with the first pending step, and picks up from there. If a requirement changes, it revisits the affected steps and keeps work that still holds. At closure, it updates the relevant project notes.

> **Experimental.** LiteSpec as a whole is experimental: the workflow and installer may change between versions and have not been validated in every client. Review the specs, changes and checks an agent produces before relying on them.

## Workflow

Each step has a verifiable outcome. The spec records where a later session can pick up the work.

1. **Explore:** inspect relevant context, record everything requested as requirements, ask what would change the result, and confirm the goal and scope.
2. **Propose:** prepare `spec.md` as an index and steps with context, tasks, and checks, and make sure every requirement has a step. A small change can use a single file.
3. **Apply:** execute authorized steps, review, run required checks, and report remaining work or readiness for Archive.
4. **Archive:** reconcile the same spec and affected living docs with final decisions, verify consistency, and archive. Invoke separately after Apply.

All generated content lives in `.litespec/`: active changes in `specs/<spec-name>/` (spec.md and steps), topic notes in `docs/` with an Obsidian-compatible `index.md`, and history in `archived/`.

**Modify (during an active change):** use `litespec-modify` when decisions or relevant files change. Apply also handles these revisions as they arise: update only affected specs and steps, reopen invalidated checks, and ask only about unresolved decisions. Valid agreements and unaffected progress are preserved; archived changes require a new linked change.

Documentation stays in the project at `.litespec/docs/`; Obsidian compatibility does not select an external vault. Each completed step records a short `Docs:` line (target topic and durable facts, or `none`) while the work is fresh; Archive consolidates those lines into small topic notes once, without rereading the whole change. A living-doc update becomes a step task only when the user requests it or other work needs it before closure. Closure verifies required docs and affected links, then reports documentation and archive paths. If no documentation update is needed, record why; do not create empty notes. Missing required documentation prevents closure.

Each `spec.md` records continuity (`preserve`, `extend`, `replace`, or `new`) and compatibility (`required`, `breaking-approved`, or `not-applicable`), with a concrete boundary for what to retain, replace, or migrate. This applies to code, documents, and other artifacts; tags alone do not authorize deletion. Record the policy once, without repeating it in every step.

Before archiving, verify tasks, acceptance, integration, compatibility, and documentation. Explicit archive authorization is also required and may be granted in advance; implementation permission alone is insufficient. Report anything missing and record `pending-verification` or `pending-confirmation` in spec.md with the outstanding item and next action so another session can resume.

**Verify (optional):** use `litespec-verify` for selected tasks, a step, or the whole active change. It records evidence and pending checks without implementing fixes or archiving; Apply still verifies its own work. Use `litespec-archive` for documentation and closure; unfinished implementation blocks archiving and is reported, not executed. Explicit documentation deliverables remain part of Apply; living-doc consolidation belongs to Archive.

**Optional single active spec.** Create the directory `.litespec/serial/` before starting sessions in this checkout. The first session claims it for the invocation; a competing session reports contention and yields. Once the session returns, another can resume the active spec; new specs wait until archival. After an interruption check the owner note and confirm that session has stopped before manually clearing `.litespec/serial/busy/`. Remove the empty serial directory when idle to opt out.

## Install

Download the package for your operating system and architecture from [GitHub Releases](https://github.com/quiro90/liteSpec/releases), extract it once, and keep the executable wherever convenient. In the download filenames, `darwin` means macOS, `amd64` means x64, and `arm64` includes Apple Silicon. The binary includes all skills and works offline. It runs without Go, Node, or Python installed.

For a project installation, copy the extracted executable into the root of your project and open a terminal there. For a global installation, you can open the terminal in the folder where you extracted it.

**Windows (PowerShell)**

```powershell
.\litespec.exe
```

**macOS and Linux**

```bash
./litespec
```

The installer opens a menu. Choose your language, installation scope, and agents. In the agent list, use ↑ and ↓ to move, **Space** to select or deselect, **Enter** to confirm, and **Esc** to cancel.

**Command-line options.** If you add the executable’s directory to your `PATH`, you can run it as `litespec`. The `init` subcommand accepts `--project "path to the project"`, `--global`, and `--uninstall`. Use `--lang en` or `--lang es` to skip language selection. With redirected input or `--plain`, enter one number or a comma-separated list such as `1,2,4`. Run `litespec --version` to check the version.

**New versions.** When a newer version is published, the installer says so and shows its download link; it never updates itself. To find out, it reads the latest version number from this repository's GitHub Releases page. Without a connection it carries on as usual, and with redirected output it does not check.

After the language, the installer reports what it found: the global installation, this project's installation and how many projects are registered. Then it asks where to install:

- **This project only:** skills go in the project folders below.
- **For all my projects (user):** skills go in each agent's user folders under your home (`~`).
- **Uninstall from every detected location:** shown only when something was found. It removes LiteSpec from the global folders and from every registered project, and keeps each project's `.litespec/` data and your other skills.

Passing `--project` or `--global` skips this question. In the agent menu, agents already installed in the chosen scope come marked, and those installed in the other scope are tagged `[global]` or `[in project]`. Both scopes can coexist; if both are present the agent may see both copies.

Every run reinstalls from scratch: it deletes the LiteSpec folders (`litespec-*`) of each selected agent, then writes the new ones. It also removes the `litespec-*` subagent profiles left by earlier versions. Unmarking an installed agent uninstalls it. Other skills, other profiles and `.litespec/` are preserved.

Each installation is recorded in `~/.litespec/installs.json` (scope, path, agents and version). That record is what lets the uninstall option find your projects; a registered project that no longer exists is reported and dropped from the record.

You can install LiteSpec for multiple agents in one run:

| Agent | Project | Global (`~/`) |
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

In the project, Codex, Antigravity and Zed share `.agents/skills/`; globally, Codex, Devin Local, Zed and MiniMax Code share `~/.agents/skills/`. Reinstalling a former ADE project installation as DAEX moves the LiteSpec skills from `.ade/skills/` to `.daex/skills/`. Zed requires a trusted project. For external agents inside Zed, select their own installer option.

The six skills and shared rules are copied. LICENSE stays at the repository root. Rules load as needed: `protocol.md` for all skills, `specification.md` when defining specifications, `steps.md` when writing or revising steps, `revision.md` when revising changes, `verification.md` when checking results, `documentation.md` when consolidating living docs, and `closure.md` when archiving. `serial.md` loads only when `.litespec/serial/` exists. Do not load the entire folder by default. Destination links or file/directory conflicts stop installation before replacement.

In a project, the installer creates an empty `.litespec/` if missing and preserves its contents if present. A global installation does not create it: the agent creates it in each project when it starts working. The agent creates `specs/`, `docs/`, and `archived/` as needed during work; documentation impact is always assessed before closure.

For project installations, if `.gitignore` already exists, the installer asks once at the end whether to exclude the LiteSpec skills you just installed. If the executable is in the project root, you can exclude the skills, the executable, or both. Enter keeps the file as it is. Existing rules and tracked files keep their status. You can reuse the same binary in other projects.

Start a new agent session and ask: **“Use litespec-explore for [your change].”** Then continue with `litespec-propose` and `litespec-apply`; you can request a specific step or all pending steps. Finish with `litespec-archive`. A clear explicit request can settle Explore without another confirmation; unresolved material questions still require answers. Confirming scope alone does not authorize implementation.

## Benchmark

The indexing requirements changed halfway through a task on tinydb. LiteSpec v0.1.9 and [OpenSpec](https://github.com/Fission-AI/OpenSpec), which inspired it, adapted their implementations and passed all 57 hidden tests by the end. The tables show how much specification text, time, and money each tool used.

| On Sonnet | OpenSpec | LiteSpec |
|---|---|---|
| Hidden tests | 57/57 | 57/57 |
| Time | 6m30s | **5m43s (−12%)** |
| Cost (USD) | 1.42 | **1.20 (−15%)** |
| Spec text (words) | 2,960 | **1,197 (−60%)** |
| New tokens | 174K | **143K (−18%)** |

| On Opus | OpenSpec | LiteSpec |
|---|---|---|
| Hidden tests | 57/57 | 57/57 |
| Time | 11m34s | **10m54s (−6%)** |
| Cost (USD) | 4.44 | **4.40 (−1%)** |
| Spec text (words) | 5,509 | **2,885 (−48%)** |
| New tokens | 251K | **236K (−6%)** |

[Full results and method](brenchmark/RESULTS.md). This is a simple, single-task benchmark: treat it as an indication.

## Build and publish

### Prerequisites

- Go 1.25 or later to build from source.
- PowerShell 7.3 or later (`pwsh`) to create distribution packages.

### Build for your system

Run these checks from the repository root.

```text
go test ./...
go vet ./...
```

On Windows, run `go build -o litespec.exe .`. On macOS and Linux, run `go build -o litespec .`.

A direct `go build` uses the version declared in `main.go`. The packaging script embeds the version supplied through `-Version`. GitHub Actions supplies the release tag.

The build embeds these paths from `lite.spec.steps/` using `go:embed`.

- `lite.spec.steps/litespec-*/SKILL.md` for skill definitions.
- `lite.spec.steps/litespec-shared/*.md` for shared rules.

The `go:embed` directive is in `lite.spec.steps/embed.go`. If you move a bundled file outside those patterns, update it. If you rename the directory, update its import in `internal/`. Rebuild after editing a skill or rule so the executable includes the new content.

The code is split by responsibility:

| Path | Contents |
|---|---|
| `main.go` | Entry point and version |
| `internal/cli` | Arguments, installer flow and new-version notice |
| `internal/ui` | Messages, languages and menus |
| `internal/installer` | Supported agents, install, uninstall, detection, registry and `.gitignore` |
| `internal/release` | Latest version published on GitHub |

### Package for distribution

From the repository root, run the packaging command with `go` on your `PATH`.

```powershell
pwsh -File scripts/package.ps1 -Version v0.1.0
```

The script builds six binaries with `CGO_ENABLED=0` and embeds the supplied version, which you can check with `litespec --version`. It writes to `dist/` by default. Use `-OutputDirectory` to choose another folder.

| Platform | Architectures | Archive |
|---|---|---|
| Windows | x64, ARM64 | `.zip` |
| macOS | x64, ARM64 | `.tar.gz` |
| Linux | x64, ARM64 | `.tar.gz` |

Each archive contains the executable, `LICENSE`, and `THIRD_PARTY_LICENSES.txt`. `SHA256SUMS.txt` lists the checksums for the six archives.

### Publish a release

Use a version tag in the form `vX.Y.Z`, with an optional prerelease suffix such as `-rc.1`. Create it on the commit you want to release and push it to GitHub.

```bash
git tag v0.1.0
git push origin v0.1.0
```

GitHub Actions runs `go test` and `go vet` on Windows, macOS, and Linux. Once all checks pass, it uses the same packaging script and uploads the archives and checksums to GitHub Releases. Tags with a suffix such as `-rc.1` are published as prereleases.

## Version numbering

LiteSpec uses the `vMAJOR.MINOR.PATCH` format.

- **Patch** increases for interface changes and small fixes.
- **Minor** increases for medium-sized changes to the specification or when the patch number has reached `999`.
- **Major** increases for a substantial change to LiteSpec or when the minor number has reached `999`.

Increasing the minor version resets the patch number to `0` (`v0.1.999` → `v0.2.0`). Increasing the major version resets both to `0` (`v0.999.0` → `v1.0.0`).

## License

[MIT](LICENSE) · Copyright (c) 2026 Juan Quiroga. Allows use, modification, and distribution, including commercial use, while retaining the copyright and license notices.

## Support the project

Consider donating if you find it useful:

<a href="https://cafecito.app/juanquiroga"><img src="https://cdn.cafecito.app/imgs/buttons/button_2.png" alt="Invitame un café en cafecito.app"></a> <a href="https://www.paypal.com/ncp/payment/PJXDUSBHSE8DE"><img src="https://www.paypalobjects.com/en_US/i/btn/btn_donateCC_LG.gif" alt="Donate with PayPal"></a>
