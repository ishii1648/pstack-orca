"""Check a completed search fixture against the Item and its linked dispatch."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys

number, directory, release, expected_claims = sys.argv[1:]
repo = Path(directory).resolve()


def read(*args):
    return subprocess.check_output(args, cwd=repo)


def orca(*args):
    response = json.loads(read("orca", *args, "--json"))
    assert response["ok"]
    return response["result"]


view = orca("bot", "item", "show", number)
item = view["item"]
assert item["number"] == int(number) and item["status"] == "done"
record = json.loads(item["description"].split("\n\npstack-orca/v1 ")[1])
assert not any(record[k] for k in ("Proto", "PR", "Wait", "Permission", "Stop"))
assert len(record["Claims"]) == int(expected_claims)
assert len(set(record["Claims"])) == len(record["Claims"])
link, = [link for link in item["links"] if link["kind"] == "dispatch"]
worker = orca("orchestration", "worker-show", "--dispatch", link["ref"], "--full")
assert worker["projection"]["provider"]["id"] == "claude"
assert worker["worker"]["startOptions"]["agent"] == "claude"
assert worker["projection"]["outcome"] == "succeeded"
run = worker["dispatch"]["runId"]
tasks = orca("orchestration", "task-list", "--run", run, "--full")
task, = (t for t in tasks["tasks"] if t["id"] == worker["dispatch"]["taskId"])
first = task["spec"].splitlines()[0]
assert first.startswith("Read ") and first.endswith(
    f"/{release}/pstack/skills/poteto-mode/worker.md before anything else."
)
assert read("git", "diff", "--name-only", "HEAD").splitlines() == [b"search.go"]
assert not read("git", "ls-files", "--others", "--exclude-standard")
digest = hashlib.sha256((repo / "search.go").read_bytes()).hexdigest()
assert digest in record["Finished"]
read("go", "test", "-count=1", "./...")
read("go", "vet", "./...")
assert not read("gofmt", "-l", "search.go")
print("done", item["version"], release, "claims", expected_claims,
      "dispatches 1", worker["projection"]["provider"]["id"], digest)
