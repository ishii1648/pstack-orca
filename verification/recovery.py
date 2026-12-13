"""Run only on a fresh fixture.sh repository and a new isolated Orca Item."""
import hashlib
import json
import subprocess
import sys
from pathlib import Path

from e2e import BOT


def exercise(item, root, journal):
    if not __debug__:
        raise RuntimeError("run without -O")
    raw = subprocess.check_output(["orca", "bot", "item", "show", str(item), "--json"])
    metadata = json.loads(raw)["result"]["item"]
    source = root / "calc.py"
    before = "def add(a, b):\n    return a - b\n"
    expected_test = "from calc import add\nassert add(7, 2) == 9\nassert add(-1, 1) == 0\n"
    if (metadata["number"] != item or root.name not in metadata["description"]
            or not root.name.startswith("project-bot.") or source.is_symlink()
            or source.read_text() != before or (root / "check.py").read_text() != expected_test
            or journal.exists() or subprocess.check_output(["git", "status", "--short"], cwd=root)):
        raise ValueError("need a clean, linked test fixture and fresh journal")

    def send(op, key, reject=False, lost=False, **args):
        previous = journal.read_bytes() if journal.exists() else b""
        at = json.loads(previous)["seq"] if previous else 0
        data = json.dumps(dict(op=op, id=key, at=at, **args))
        result = subprocess.run([sys.executable, str(BOT), str(journal)], input=data, text=True,
                                stdout=subprocess.DEVNULL if lost else subprocess.PIPE,
                                stderr=subprocess.PIPE)
        if reject:
            assert result.returncode == 2 and previous == journal.read_bytes()
            print(op, result.stderr.strip())
            return
        result.check_returncode()
        if lost:
            print(op, "response discarded")
            return
        state = json.loads(result.stdout)
        print(op, state["seq"], state["status"], state["ready"], state["dispatch"])
        return state

    def test():
        return subprocess.run([sys.executable, "-B", "check.py"], cwd=root).returncode

    def proof(step):
        return dict(playbook="Bug fix", source="poteto-mode/playbooks/bug-fix.md",
                    why="incorrect addition", artifact="calc.py", steps=[step])

    send("start", "intake", item=item, goal="repair addition", scope=str(root), product="calc.py",
         allow=["edit calc.py"], forbid=["publish"], owner="owner", checks=["sum"],
         independent=False, final="repair", task={"proto": False}, global_defaults={"pr": False},
         project={"proto": True}, jobs={"inspect": [], "repair": ["proto"]})
    send("hold", "hold", job="repair", reason="need baseline", until="failure reproduced")
    assert send("claim", "inspect", job="inspect")["dispatch"] == "inspect"
    assert test() == 1
    old = hashlib.sha256(source.read_bytes()).hexdigest()
    send("report", "baseline", attempt="inspect", revision=old, proof=proof("check.py failed"))
    send("unblock", "diagnosed", job="repair", evidence="subtraction reproduced")
    send("claim", "attempt1", job="repair", lost=True)
    assert send("claim", "attempt1", job="repair")["dispatch"] is None
    send("unknown", "unsure")
    send("claim", "double", job="repair", reject=True)
    assert source.read_text() == before and test() == 1
    source.write_text(before.replace("a - b", "a + b"))
    send("retry", "corrected", attempt="attempt1", changed=True, cause="subtraction",
         correction="verified previous result, replaced subtraction")
    assert send("claim", "attempt2", job="repair")["dispatch"] == "attempt2"
    assert test() == 0
    new = hashlib.sha256(source.read_bytes()).hexdigest()
    send("report", "late", reject=True, attempt="attempt1", revision=old, proof=proof("late"))
    send("report", "fixed", attempt="attempt2", revision=new, proof=proof("check.py passed"))
    finish = dict(revision=new, result="calc.py", unperformed="no publication",
                  safety="only calc.py changed", safe=True, authorized=True)
    send("finish", "premature", reject=True, **finish)
    check = dict(condition="sum", author="worker", verifier="worker", evidence="check.py", passed=True)
    send("check", "old", reject=True, revision=old, **check)
    send("check", "current", revision=new, **check)
    assert subprocess.check_output(["git", "status", "--short"], cwd=root) == b" M calc.py\n"
    assert send("finish", "verified", **finish)["status"] == "success"
    print(item, old, new)


if __name__ == "__main__":
    exercise(int(sys.argv[1]), Path(sys.argv[2]), Path(sys.argv[3]))
