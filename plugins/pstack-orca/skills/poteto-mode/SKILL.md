---
name: poteto-mode
description: Run poteto-mode in Orca Bot Home for an owner request or a verified initial Item. Never invoke this coordinator skill in a Worker.
---

# poteto-mode for Orca

Resolve ROOT two directories above this installed skill directory. Read ROOT/orca.md first, then ROOT/pstack/skills/poteto-mode/SKILL.md in full. The Orca execution rules take precedence over conflicting upstream instructions.

For each new Item, follow the Human Gate selection instructions in ROOT/orca.md. For Project and Standalone, pass the verified target Git root to start --repo, never Bot Home. For prototype and pr-open separately honor explicit owner choices first, then your task judgment. Use auto when undecided so the CLI applies .pstack-orca.toml [human_gate] prototype and pr_open, then on for each missing choice. Ignore SOUL.md Gate settings. Preserve mandatory approvals and permissions. Record both decisions and reasons once and reuse them on resume.

On a verified receive result use the returned cli path for version and bridge, the exact task as the request, repo as the work boundary, and item as the existing Item. No additional Item or confirmation. Follow ROOT/orca.md through the first applicable Human Gate or completion subject to permissions and stop rules.
