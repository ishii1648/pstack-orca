"""Read existing Orca answers into fresh private journals. Never repeat the operation."""
import argparse
import hashlib
import json
import subprocess
import sys
import tempfile
from pathlib import Path

from e2e import BOT, REQUEST

sys.path.insert(0, str(BOT.parent))
from bot import presentation_matches


def replay(item, question, reply, target, kind):
    version = hashlib.sha256(target.read_bytes()).hexdigest()
    rows = json.loads(subprocess.check_output(["orca", "bot", "item", "show", str(item), "--json"]))
    events = {r["id"]: r for r in rows["result"]["events"]}
    context = events[question]["data"]["ask"]["context"]
    if not presentation_matches(context, str(target), version):
        raise ValueError("not the presented file")
    with tempfile.TemporaryDirectory() as tmp:
        path = Path(tmp) / "task.json"
        seq = 0

        def send(op, **data):
            nonlocal seq
            event = dict(op=op, at=seq, id=str(seq + 1)) | data
            out = json.loads(subprocess.check_output([sys.executable, str(BOT), str(path)],
                                                     input=json.dumps(event).encode()))
            seq = out["seq"]
            return out

        request = REQUEST | dict(item=item, scope=str(target), goal="read-only replay",
                                 allow=[], product=target.name, jobs={"observe": []})
        if kind == "proto":
            send("start", **request, task={"proto": True})
            send("present", gate="proto", id=question, target=str(target), revision=version,
                 entry=str(target), mock="none", limits="int", how=context, delta="none",
                 rationale=context, impact="local", unknowns="invalid input", validation=context)
            state = send("answer", source=reply, actor="owner", card=question, target=str(target),
                         gate="proto", revision=version, decision="approve")
            assert state["approved"]["proto"]["source"] == reply
        else:
            operation = dict(question=question, label="複製を許可", target=str(target), revision=version,
                             reason="owner permission", action="exclusive copy", impact="local")
            send("start", **request, permission=operation)
            if target.with_name("approved-copy.py").read_bytes() != target.read_bytes():
                raise ValueError("missing or different copy")
            state = send("permission", source=reply, actor="owner", operation=operation,
                         evidence="existing copy compared")
            assert state["receipt"]["source"] == reply
        print(item, question, reply, kind, version, "verified (read only)")


if __name__ == "__main__":
    cli = argparse.ArgumentParser()
    cli.add_argument("kind", choices=["proto", "permission"])
    cli.add_argument("item", type=int)
    cli.add_argument("question")
    cli.add_argument("reply")
    cli.add_argument("target", type=Path)
    args = cli.parse_args()
    replay(args.item, args.question, args.reply, args.target, args.kind)
