---
name: litespec-apply
description: Execute authorized LiteSpec steps and verify outcomes without archiving.
---

Read the [shared rules](../litespec-shared/protocol.md).

1. On direct entry, locate the requested change. If the request is to implement new work without an active spec, run Explore then Propose in the same session before editing. For an existing change read spec.md and fill only the missing stage. Require confirmed Explore, ready/implementing state and implementation authorization covering this work.
2. Execute requested steps or authorized pending work in dependency order. Complete prerequisites first if authorized; otherwise report blockers.
   On resuming, compare the actual diff with the first pending step before editing. Reconcile checks and remaining scope; verify completed work and continue only what remains.
3. Before editing, compare the current step's inputs and acceptance to the recorded contract, then execute it yourself. Include required documentation. Record the step once, when it finishes or blocks; set the change to implementing in that same edit. On a changed contract or a new user request follow [incremental revision](../litespec-shared/revision.md).
4. Follow [verification](../litespec-shared/verification.md) per step. Check remaining tasks/evidence; once all steps finish, verify the whole change.
5. Report blockers/next action or readiness for litespec-archive. Keep implementing; invoke Archive separately for living-doc consolidation and archiving.
