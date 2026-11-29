---
name: litespec-propose
description: Turn confirmed LiteSpec exploration into a minimal index and executable steps. Does not implement code.
---

Read the [shared rules](../litespec-shared/protocol.md), [specification contract](../litespec-shared/specification.md) and [step contract](../litespec-shared/steps.md).

1. Read spec.md and only relevant findings. Require recorded Explore confirmation; if missing or invalid, complete litespec-explore first.
2. Build the fewest independently verifiable steps under the specification and step contracts. Carry continuity constraints into affected tasks and acceptance, including authorized removal/migration.
3. Record explicit prerequisites without cycles; order steps accordingly.
4. For revised decisions or source discrepancies, read and follow [incremental revision](../litespec-shared/revision.md), preserving implementing state if execution has begun. Otherwise keep draft while material definitions are missing, ready when specified. Never treat assumptions as agreements.

Continue only when implementation is authorized, and then by invoking the litespec-apply skill, not by editing code directly.
