---
name: litespec-propose
description: Turn confirmed LiteSpec exploration into a short index and executable steps that cover every requirement. Does not implement code.
---

Read the [shared rules](../litespec-shared/protocol.md), [specification contract](../litespec-shared/specification.md) and [step contract](../litespec-shared/steps.md).

1. Read spec.md and only relevant findings. Require recorded Explore confirmation; if missing or invalid, complete litespec-explore first.
2. Build the fewest independently verifiable steps under the specification and step contracts. Carry continuity constraints into affected tasks and acceptance, including authorized removal/migration.
3. Record explicit prerequisites without cycles; order steps accordingly.
4. For revised decisions or source discrepancies, read and follow [incremental revision](../litespec-shared/revision.md), preserving implementing state if execution has begun. Otherwise keep draft while material definitions are missing.
5. Before marking ready, reread the user's requests and the agreement. Each point must be a requirement, an assumption, an explicit exclusion or a question, and each requirement must belong to a step with acceptance that shows it. Fix gaps first, then summarize exclusions, assumptions and questions for the user.

Continue only when implementation is authorized, and then by invoking the litespec-apply skill, not by editing code directly.
