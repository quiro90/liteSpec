# Shared rules

Follow project instructions identified by the user or client. Load required rules only when missing from context or changed.

If the project directory `.litespec/serial/` exists, acquire the [single-change claim](serial.md) before proceeding.

- **Language:** use the user's language for communication and new specs; preserve existing document languages, paths, skill names, states, and policy tags.
- **Record:** keep each change's spec.md, steps, and notes in `.litespec/specs/<spec-name>/` relative to the project root. Create directories as needed without collisions.
- **Requests:** record everything the user asks for about the change, including passing remarks and requests made during the work, and keep their specific names, values and wording. If something is left out, tell the user and record why; never drop it silently.
- **Questions:** a question is material when its answer would change the result, scope, compatibility, acceptance or the split into steps. Ask those together before work starts. For everything else, such as names, defaults and messages, choose the sensible option and record it as an assumption the user can correct. If a material question can only be answered later, block the step that needs it and name the question there.
- **Agreement:** record the explicit request/answers and agreed scope in spec.md. Clear requests settle Explore. Suggestions, assumptions and source edits are not agreements. Record implementation and archive authorizations separately with their scopes; scope confirmation and ready status authorize neither. Reuse valid agreements; never invent them.
- **States:** change = draft (material unknowns outside blocked steps) / ready (specified) / implementing (including interrupted work) / done (closed). Step = pending / blocked / done, stored only in the index or beside an inline step.
- **Freshness:** reuse current findings. Recheck only the affected sections when inputs change, evidence conflicts or a check fails. Use incremental revision for discrepancies.

## Context

Write what another session needs to continue without asking or guessing: requirements, constraints, decisions and their reasons, unresolved questions, execution guidance, and evidence. Keep files short by stating each fact once, in plain sentences, and by referencing paths/symbols instead of copying them. When unsure whether something matters, keep it in one line. Omit empty sections, transcripts, large excerpts, and work logs; never copy these rules into specs.

Use spec.md and the current step. Open only the source sections needed for the task. Consult other notes or steps only to fill a specific gap.
