"""Replay a delivery.sh journal against the original, already finished Orca Item."""
import hashlib
import json
import subprocess
import sys
import tempfile
from pathlib import Path

from e2e import BOT


def main(journal):
    source = json.loads(journal.read_text())
    request = source["request"]
    item = json.loads(subprocess.check_output([
        "orca", "bot", "item", "show", str(request["item"]), "--json"]))["result"]["item"]
    links = [link for link in item["links"] if link["kind"] == "dispatch"]
    assert len(links) == 1 and item["status"] == "done"
    link = links[0]
    assert link["state"] == "completed"
    assert link["ref"] == source["done"]["research"]["id"]
    assert link["latest"] == source["done"]["fix"]["id"]
    root = Path(request["scope"])
    digest = hashlib.sha256((root / "calc.py").read_bytes()).hexdigest()
    assert digest == source["result"]["revision"] and digest in link["report"]["body"]
    assert subprocess.check_output(["git", "status", "--short"], cwd=root) == b" M calc.py\n"
    assert (root / "check.py").read_text() == "from calc import add\nassert add(7, 2) == 9\nassert add(-1, 1) == 0\n"
    assert (root / "calc.py").read_text() == "def add(a, b):\n    return a + b\n"
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / "replay.json"
        for event in source["history"] * 2:
            before = path.read_bytes() if path.exists() else None
            result = json.loads(subprocess.check_output(
                [sys.executable, str(BOT), str(path)], input=json.dumps(event).encode()))
            if result["seq"] > event["at"] + 1 or before == path.read_bytes():
                assert before == path.read_bytes() and result["dispatch"] is None
            print(event["op"], result["seq"], result["status"], result["dispatch"])
        assert result["status"] == "success" and result["result"]["revision"] == digest
        print("verified", request["item"], digest)


if __name__ == "__main__":
    main(Path(sys.argv[1]))
