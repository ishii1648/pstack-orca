"""Drive real process failures in a temporary task without touching the user's pstack."""
import json
import subprocess
import sys
from pathlib import Path

from e2e import BOT, REQUEST, ROOT

root = Path(subprocess.check_output(["sh", str(ROOT / "verification/fixture.sh")], text=True).strip())
path = root / ".git" / "test.json"
state = {"seq": 0}


def send(op, **data):
    event = dict(op=op, at=state["seq"], id=str(state["seq"] + 1)) | data
    result = json.loads(subprocess.check_output([sys.executable, str(BOT), str(path)],
                                               input=json.dumps(event).encode()))
    state.update(result)
    print(op, state["status"], state["ready"])


send("start", **(REQUEST | dict(scope=str(root), jobs={"inspect": [], "repair": []})))
send("claim", job="inspect")
missing = root / ".agents/skills/poteto-mode/SKILL.md"
try:
    missing.read_text()
except FileNotFoundError:
    send("missing", attempt=state["dispatch"], feature="required local skill", impact="not inspected")
else:
    raise AssertionError("expected empty skill directory")
assert "inspect" in state["blocked"]
for i in range(2):
    send("claim", job="repair")
    failure = subprocess.run([sys.executable, "-B", "check.py"], cwd=root, capture_output=True)
    assert failure.returncode == 1 and b"AssertionError" in failure.stderr
    if i == 0:
        (root / "calc.py").write_text("def add(a,b):\n    return a + b + 1\n")
    send("retry", attempt=state["dispatch"], changed=i == 0, cause=["subtract", "offset"][i],
         correction=["changed operator but added offset", "no change"][i])
assert state["ready"] == [] and "repair" in state["blocked"]
send("failed", reason="checks failed", unperformed="delivery")
assert state["status"] == "failed"
