---
name: create-bot
description: Propose a local Orca Bot only when the user explicitly invokes create-bot with fixed arguments.
---

# Create an Orca Bot

Only in the originating local Bot Home. Use the literal arguments after the skill name in Codex or below in Claude Code. Never infer settings from a task. Do not read or execute the task file.

Use only these flag/value pairs in any order, each once. Require --request ID --mode project|standalone --name NAME --repo /absolute/git/root. Allow --task-file /absolute/path, required for standalone. Reject missing, duplicate, unknown or empty input. Split on spaces only. Reject quotes, newlines, escapes, substitutions and characters outside letters, digits, dot, slash, underscore and hyphen. Never run a raw argument string. Single-quote each token separately and preserve its exact text and order.

Run only `pstack-orca create` with those arguments, once. Do not propose another card, handle approval, start poteto-mode, create an Item, send a task, delegate, or follow up in the originating Bot. Only the user can confirm **Create bot**. Report the returned status. An offer is not a receipt. An unknown outcome must be reconciled before any further action.

## Literal arguments

$ARGUMENTS
