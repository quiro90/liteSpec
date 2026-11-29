# Benchmark results

English | [Español](RESULTADOS.md)

## Summary

LiteSpec v0.1.9 and [OpenSpec](https://github.com/Fission-AI/OpenSpec) solved the same task with the same result: 57 of 57 hidden tests in every run. LiteSpec did it **faster, with less than half the specification text, and at the same or a lower cost**.

| On Sonnet | OpenSpec | LiteSpec |
|---|---|---|
| Hidden tests | 57/57 | 57/57 |
| Time | 6m30s | **5m43s (−12%)** |
| Cost (USD) | 1.42 | **1.20 (−15%)** |
| New tokens | 174K | **143K (−18%)** |
| Spec text (words) | 2,960 | **1,197 (−60%)** |

| On Opus | OpenSpec | LiteSpec |
|---|---|---|
| Hidden tests | 57/57 | 57/57 |
| Time | 11m34s | **10m54s (−6%)** |
| Cost (USD) | 4.44 | **4.40 (−1%)** |
| New tokens | 251K | **236K (−6%)** |
| Spec text (words) | 5,509 | **2,885 (−48%)** |

Averages of 2 runs per variant, except LiteSpec on Opus (1 run). This is a simple, single-task benchmark: treat it as an indication.

## The test

- **Project:** [tinydb](https://github.com/msiemens/tinydb) v4.9.0, written in Python: about 2,300 lines and 218 tests.
- **Task:** three stages, run in the same session:
  1. Sorted secondary indexes with binary search.
  2. **Change of decision:** the index becomes lazy, and compound indexes are added.
  3. `search()` uses the indexes with no visible change for users; the change is then documented and archived.
- **Evaluation:** 57 hidden tests the agent never sees. They compare results against a full scan on random data and include performance checks.
- **Setup:** `claude -p` with no human input, with Claude Sonnet and with Claude Opus as the main agent.

LiteSpec was designed by studying how OpenSpec works and owes it the explore, propose, apply and archive cycle. OpenSpec produces richer documentation (proposal, design, specs and tasks); LiteSpec aims for the minimum needed to execute and resume the work.

## From v0.1.8 to v0.1.9

v0.1.9 runs only each step's tests and the full suite once at the end, and updates the spec once per step.

| On Sonnet | Test runs | Cost (USD) | Time |
|---|---|---|---|
| LiteSpec v0.1.8 (4 runs) | 12 to 14 | 1.30 | 6m40s |
| **LiteSpec v0.1.9** (2 runs) | **6 and 7** | **1.20** | **5m43s** |

## All runs

| Run | Version | Model | New tokens¹ | USD² | Time | Hidden tests | Own tests | Spec words | Lines |
|---|---|---|---|---|---|---|---|---|---|
| openspec-1 | — | Sonnet | 181.8K | 1.52 | 7m01s | 57/57 | +45 | 3,479 | +1,106 |
| openspec-3 | — | Sonnet | 166.1K | 1.32 | 6m00s | 57/57 | +19 | 2,441 | +863 |
| litespec-1 | v0.1.8 | Sonnet | 147.9K | 1.26 | 6m15s | 57/57 | +24 | 1,186 | +909 |
| litespec-2 | v0.1.8 | Sonnet | 176.9K | 1.58 | 8m13s | 57/57 | +51 | 991 | +1,161 |
| litespec-4³ | v0.1.8 | Sonnet | 141.8K | 1.10 | 5m16s | 57/57 | +19 | 619 | +789 |
| litespec-5³ | v0.1.8 | Sonnet | 150.4K | 1.27 | 6m54s | 57/57 | +22 | 1,317 | +819 |
| litespec-6 | v0.1.9 | Sonnet | 141.4K | 1.20 | 5m55s | 57/57 | +37 | 1,384 | +761 |
| litespec-7 | v0.1.9 | Sonnet | 145.3K | 1.20 | 5m31s | 57/57⁴ | +27 | 1,010 | +828 |
| openspec-2 | — | Opus | 231.1K | 4.16 | 10m18s | 57/57 | +158 | 5,160 | +1,638 |
| openspec-4 | — | Opus | 270.3K | 4.72 | 12m50s | 57/57 | +143 | 5,857 | +2,056 |
| litespec-3 | v0.1.8 | Opus | 238.7K | 4.31 | 11m25s | 57/57 | +221 | 2,675 | +1,710 |
| litespec-8 | v0.1.9 | Opus | 236.4K | 4.40 | 10m54s | 57/57 | +20 | 2,885 | +1,266 |

¹ New tokens = input + cache writes + output.
² The `total_cost_usd` that `claude -p` reported at the end of stage 3, for the whole session.
³ These used an earlier version of the rules that also tagged each step with a difficulty label.
⁴ Failed 2 and 4 hidden tests in stages 1 and 2; finished at 57/57.

Every run kept the original suite free of regressions and updated the docs (`usage.rst` and `changelog.rst`).

## Delegation (dropped)

An earlier version delegated simple steps to subagents on cheaper models. It cost 31% to 59% more, because each subagent rereads the context from scratch, and it was removed. That data is in the git history (commit `5742571` and earlier).

## Files

- [How to run the benchmark](README.md) (Spanish)
- Stage prompts: [1](etapas/1.md), [2](etapas/2.md), [3](etapas/3.md)
- [Report per stage and per model](resultados/REPORTE.md), with raw data in [`resultados/`](resultados/)
- [Spec quality rubric](rubrica.md), not yet applied

To reproduce: run `pwsh -File setup.ps1`, then `pwsh -File correr.ps1 -Corrida <folder> -Modelo <opus|sonnet>` for each variant.
