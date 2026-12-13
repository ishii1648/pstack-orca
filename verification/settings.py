"""Exercise all settings using local artifacts without issuing any owner requests."""
import hashlib
import json
import subprocess
import sys
import tempfile
from pathlib import Path

from e2e import BOT, REQUEST, ROOT, card


def main():
    rev, path = subprocess.check_output(["sh", str(ROOT / "verification/local-request.sh")],
                                        text=True).splitlines()
    root = Path(path)
    demo = root / "try.py"
    demo.write_text("from calc import add\nimport sys\nprint(add(*map(int,sys.argv[1:])))\n")
    version = hashlib.sha256(demo.read_bytes() + (root / "calc.py").read_bytes()).hexdigest()
    assert subprocess.check_output([sys.executable, "-B", str(demo), "7", "2"]) == b"9\n"
    print("try:", sys.executable, "-B", demo, "7 2")
    print("local request:", root / "request.txt", rev)
    for a, b in [(True, True), (True, False), (False, True), (False, False)]:
        with tempfile.TemporaryDirectory() as tmp:
            journal = Path(tmp) / "trial.json"

            def run(event):
                return json.loads(subprocess.check_output([sys.executable, str(BOT), str(journal)],
                                                         input=json.dumps(event).encode()))

            state = run(REQUEST | dict(jobs={"research": [], "edit": ["proto"], "deliver": ["edit", "pr"]}, op="start", at=0, id="local", project={"pr": b},
                                       task={"proto": a}, global_defaults={"proto": True, "pr": True}))
            assert state["gates"]["proto"]["enabled"] == a and state["gates"]["pr"]["enabled"] == b
            if a:
                state = run(card("proto", version) | dict(op="present", id="local-demo", at=1,
                            entry=str(demo), how="python3 -B try.py 7 2", target=str(demo)))
            elif b:
                state = run(card("pr", rev) | dict(op="present", id="local-request", at=1,
                            url=(root / "request.txt").as_uri(), changes=(root / "changes.diff").read_text()))
            assert set(state["cards"]) == ({"proto"} if a else {"pr"} if b else set())
            print(a, b, "first", list(state["cards"]), "ready", state["ready"])


if __name__ == "__main__":
    main()
