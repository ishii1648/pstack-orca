---
name: poteto-mode
description: Run poteto-mode in Orca Bot Home for a direct owner request or an existing Item. Never invoke this coordinator skill in a Worker.
---

# poteto-mode for Orca

Resolve ROOT two directories above this installed skill directory. Read ROOT/orca.md first, then ROOT/pstack/skills/poteto-mode/SKILL.md in full. The Orca execution rules take precedence over conflicting upstream instructions.

Handle the request in this Home. Match existing Items before starting. For a new request choose both Human Gates using ROOT/orca.md, then run pstack-orca begin once with the original request and reasons. Include --repo only for an explicitly designated Git root. Resolve ambiguity before working. Use the returned Item and repo. Never add a second Item or call start after begin. Resume existing work with its recorded target, decisions and reasons. Preserve all permissions and stop rules. Continue to the first applicable Human Gate or completion without a separate setup step.

## Owner request

$ARGUMENTS
