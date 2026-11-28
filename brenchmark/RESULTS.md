# Benchmark results

English | [Español](RESULTADOS.md)

> **This is a basic benchmark:** three variants, one task, and one or two runs per variant. Treat the results as a rough guide, not a conclusion; differences around 15% may be noise.

## Why it exists

LiteSpec was designed by studying how [OpenSpec](https://github.com/Fission-AI/OpenSpec) works and owes a lot to it, including the explore, propose, apply and archive cycle. This benchmark does not try to decide which workflow is "better". It asks how many tokens and how much time each one spends to reach the same result on a concrete, verifiable task. OpenSpec produces richer documentation (proposal, design, specs and tasks), which has value these numbers do not capture.

## What was tested

- **Project:** [tinydb](https://github.com/msiemens/tinydb) v4.9.0, written in Python: about 2,300 lines and 218 tests.
- **Task:** three stages, run in the same session:
  1. Sorted secondary indexes with binary search.
  2. **Change of decision:** the index becomes lazy, and compound indexes are added.
  3. `search()` uses the indexes with no visible change for users; the change is then documented and archived.
- **Evaluation:** 57 hidden tests the agent never sees. They compare results against a full scan on random data and include performance checks.
- **Setup:** every variant ran on the same model (Claude Sonnet) with `claude -p` and no human input.

The task is of **medium difficulty**: a known algorithm, a precise contract, and about 800 to 1,100 changed lines across code, tests and docs.

## Results

| Variant | New tokens¹ | Weighted cost² | Agent time | Hidden tests | Spec words |
|---|---|---|---|---|---|
| OpenSpec | 181.8K | 893K | 7m01s | 57/57 | 3,479 |
| LiteSpec Classic | 176.9K (−3%) | 956K (+7%) | 8m13s (+17%) | 57/57 | 991 (−72%) |
| LiteSpec Adaptive | 150.4K (−17%) | 747K (−16%) | 6m54s (−2%) | 57/57 | 1,317 (−62%) |

Percentages are relative to OpenSpec.
¹ New tokens = input + cache writes + output.
² Weighted cost = input×1 + cache write×1.25 + cache read×0.1 + output×5. It approximates relative cost for a single model.

### Reading the numbers

- **All three variants solved the task.** Each one passed all 57 hidden tests, kept the original suite passing and updated the docs.
- **LiteSpec Classic costs about the same as OpenSpec.** The cost difference is within noise. What changes is the volume of specification text, which is about 70% smaller.
- **LiteSpec Adaptive was the cheapest variant in both runs.** Its weighted cost was 16% to 31% lower than OpenSpec's.
- **On a medium-difficulty task, Adaptive saves roughly 15 to 30%.** On longer tasks with more steps the savings could grow, because `easy` and `medium` steps move to cheaper models and the main agent's context stays small. That is a theoretical expectation; it has not been measured.

### First run (for reference)

In the first run, both LiteSpec variants followed only the top-level `SKILL.md` and never opened the shared rules it links to, so their workflow was shorter than designed. That made them cheaper (Adaptive −31%, Classic −17%), but it was not the intended behavior. The fix was to inline the key rules in `litespec-propose` and `litespec-apply`. The table above uses the corrected run.

| Variant (run 1) | New tokens | Weighted | Time | Hidden tests |
|---|---|---|---|---|
| LiteSpec Classic | 147.9K | 741K | 6m15s | 57/57 |
| LiteSpec Adaptive | 141.8K | 616K | 5m16s | 57/57 |

### Delegation

In runs 1 and 2, Adaptive delegated no steps. The model read the rule, rated the steps `medium`, and implemented them itself. Its savings therefore come from a shorter workflow, not from cheaper models.

In run 3, delegation was made an explicit obligation. Adaptive launched 5 subagents: 4 `litespec-medium` (Sonnet) and 1 `litespec-easy` (Haiku).

| Adaptive | New tokens | Weighted | USD³ | Time | Hidden tests | Own tests |
|---|---|---|---|---|---|---|
| No delegation (run 2) | 150.4K | 747K | 1.27 | 6m54s | 57/57 | +22 |
| Delegating (run 3) | 449.8K | 1,588K | 2.42 | 6m44s | 57/57 | +149 |
| OpenSpec, for reference | 181.8K | 893K | 1.52 | 7m01s | 57/57 | +45 |

³ The `total_cost_usd` that `claude -p` reported at the end of stage 3. It is cumulative, so it covers the whole session.

**Delegating cost about 90% more than not delegating, and about 60% more than OpenSpec.** Two things caused this:

- The main agent was also Sonnet, so handing a `medium` step to a Sonnet subagent did not lower the price per token. It only added the cost of starting a fresh context, which each subagent rebuilt by itself (50K to 70K tokens per stage).
- The subagents wrote many more tests (+149). That is better coverage, but it also costs more tokens.

Delegation can only save money when the main agent is more expensive than the workers (for example, Opus delegating to Sonnet and Haiku) and when steps are large enough to pay for a fresh context. This task met neither condition.

### Opus as the parent (run 4)

In this run the main agent was Opus. Adaptive delegated 5 steps to `litespec-medium` (Sonnet) and did not use `litespec-easy`.

| | New tokens | USD | Time | Hidden tests | Own tests | Spec words |
|---|---|---|---|---|---|---|
| Opus (parent) | 198.1K | 3.74 | | | | |
| Sonnet (workers) | 303.2K | 1.70 | | | | |
| **Total** | 501.4K | **5.44** | 15m47s | 57/57 | +115 | 3,389 |

- **The split worked as intended:** Sonnet did most of the work (303K tokens against Opus's 198K) for less than half the cost.
- **Opus was more thorough:** it wrote more specs (8 files) and more tests, and took more than twice as long.
- **This run cannot show whether delegation saves money yet.** That needs a baseline with Opus and no delegation, or OpenSpec on Opus; the other runs used Sonnet as the parent and are not comparable. That run is still pending.

## Quality

| Indicator | OpenSpec | Classic | Adaptive |
|---|---|---|---|
| Hidden tests (correctness and performance) | 57/57 | 57/57 | 57/57 |
| Regressions in the original suite | 0 | 0 | 0 |
| Tests added by the agent | +45 | +51 | +22 |
| Docs updated (`usage.rst`, `changelog.rst`) | yes | yes | yes |
| Lines added | +1,106 | +1,161 | +819 |

- **Functionality:** the hidden tests found no difference between the three variants.
- **Agent-written tests:** Adaptive wrote less than half as many tests as the other two. That lowers its cost, but it also leaves the repository with less of a safety net.
- **Still pending:** the [spec quality rubric](rubrica.md) has not been applied yet. It covers clarity, traceability of the decision change, and leftovers from old decisions.

## Full tests

- [How to run the benchmark](README.md) (Spanish)
- Stage prompts: [1](etapas/1.md), [2](etapas/2.md), [3](etapas/3.md)
- [Report with every run, per stage and per model](resultados/REPORTE.md)
- Raw measurements and evaluations: [`resultados/`](resultados/)
- [Spec quality rubric](rubrica.md)

To reproduce: run `pwsh -File setup.ps1`, then `pwsh -File correr.ps1 -Corrida <folder>` for each variant.
