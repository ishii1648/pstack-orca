"""Read-only check of a completed initial task on the local Orca host."""

import json
import re
import subprocess
import sys
from pathlib import Path

request_id, task_file, repo, commit = sys.argv[1:]
assert re.fullmatch(r"[A-Za-z0-9][A-Za-z0-9_-]{0,63}", request_id)
state = Path.home() / ".pstack-orca-handoffs" / (request_id + ".json")
receipt = json.loads(state.read_bytes())
request = receipt["Request"]
assert request["ID"] == request_id
assert request["Repo"] == str(Path(repo).resolve())
assert request["Task"].encode() == Path(task_file).read_bytes()
assert receipt["Phase"] == "accepted" and receipt["Item"] > 0
assert receipt["Origin"] != receipt["Target"]
assert receipt["Target"] not in receipt["Before"]


def orca(*args):
    data = json.loads(
        subprocess.check_output(
            ["orca", "bot", *args, "--environment", "local", "--json"]
        )
    )
    assert data["ok"]
    return data["result"]


bots = orca("list")["bots"]
title = "poteto-mode " + request_id + " " + receipt["Token"]
for role in ("Origin", "Target"):
    (bot,) = [b for b in bots if b["id"] == receipt[role]]
    assert bot["agent"] == receipt["Agent"]
    matches = []
    cursor = []
    while True:
        page = orca("item", "list", "--bot", bot["name"], "--all", *cursor)
        assert page["botId"] == receipt[role]
        matches.extend(i for i in page["items"] if i["title"] == title)
        if not page.get("nextCursor"):
            break
        cursor = ["--cursor", page["nextCursor"]]
    if role == "Origin":
        assert not matches
    else:
        assert bot["name"] == request["Name"]
        (match,) = matches
        assert match["number"] == receipt["Item"]

view = orca("item", "show", str(receipt["Item"]))
item = view["item"]
assert item["owner"]["botId"] == receipt["Target"] and item["chat"]["kind"] == "home"
assert item["title"] == title
body, raw = item["description"].split("\n\npstack-orca/v1 ")
assert json.loads(body) == {"repo": request["Repo"], "task": request["Task"]}
record = json.loads(raw)
assert record["ProtoReason"] and record["PRReason"]
assert not record["Stop"] and not record["Permission"] and not record["Wait"]
assert item["status"] == "done" and record["Finished"]
assert (
    subprocess.check_output(["git", "-C", repo, "rev-parse", "HEAD"]).decode().strip()
    == commit
)
assert not subprocess.check_output(["git", "-C", repo, "status", "--porcelain"])
print(
    request["Mode"],
    item["number"],
    item["version"],
    item["status"],
    record["Proto"],
    record["PR"],
)
