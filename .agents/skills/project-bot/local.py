"""Resume explicitly authorized, create-only local deliveries. No command execution."""
import argparse
import hashlib
import json
import math
import os
from pathlib import Path
import re
import sys
import tempfile
import time

from bot import TERMINAL, fields, locked, record, require


def validate(request, journal):
    root = Path(request["scope"])
    require(root.is_absolute() and root.is_dir() and root == root.resolve(), "use a private absolute directory")
    outputs = set()
    for job, spec in request["local"].items():
        require(job in request["jobs"], "unplanned job")
        fields(spec, "source target sha256")
        require(re.fullmatch("[0-9a-f]{64}", spec["sha256"]), "expected SHA-256")
        for name in (spec["source"], spec["target"]):
            require(Path(name).name == name and not name.startswith("."), "use flat file names")
            require(root / name not in (journal, Path(str(journal) + ".lock")), "reserved journal path")
        target = spec["target"]
        require(target not in outputs and target != spec["source"], "duplicate output")
        outputs.add(target)
        grant = "create:" + target
        require(grant in request["allow"] and grant not in request["forbid"], "missing create permission")
        if "deadline" in spec:
            require(math.isfinite(spec["deadline"]), "deadline must be epoch seconds")
        if "requires" in spec:
            fields(spec, "requires")
            require((root / spec["requires"]).resolve().is_relative_to(root), "skill outside scope")
    return root


def matches(path, digest):
    return path.is_file() and not path.is_symlink() and hashlib.sha256(path.read_bytes()).hexdigest() == digest


def verify_link(stage, output, digest):
    require(matches(output, digest) and not stage.is_symlink() and stage.samefile(output),
            "output absent, changed or replaced: " + output.name)


def advance(journal):
    state = record(journal, {"op": "show"})
    if state["status"] in (*TERMINAL, "stopped", "unknown"):
        return state
    request = state["request"]
    root = validate(request, journal)
    plan = request["local"]

    def write(op, **data):
        nonlocal state
        state = record(journal, dict(op=op, id=f"local-{state['seq'] + 1}", at=state["seq"], **data))
        return state

    for job, report in state["done"].items():
        if job in plan:
            spec = plan[job]
            verify_link(root / report["stage"], root / spec["target"], spec["sha256"])

    attempt = state.get("active")
    if attempt:
        if "stage" not in attempt or attempt["job"] not in plan:
            return state
        spec = plan[attempt["job"]]
        output = root / spec["target"]
        verify_link(root / attempt["stage"], output, spec["sha256"])
        write("report", attempt=attempt["id"], revision=spec["sha256"], stage=attempt["stage"],
              effect="recovered", proof=attempt["proof"])
        return None

    wait = state.get("wait")
    if wait and wait["job"] in plan:
        spec = plan[wait["job"]]
        valid = matches(root / spec["source"], spec["sha256"])
        if valid or time.time() >= float(wait["deadline"]):
            write("wake", registration=wait["registration"], satisfied=valid,
                  evidence=spec["sha256"] if valid else "deadline without expected input")
            return None

    for job in state["ready"]:
        if job not in plan:
            continue
        spec = plan[job]
        source, target = root / spec["source"], root / spec["target"]
        if "requires" in spec:
            try:
                text = (root / spec["requires"]).read_text()
                if not text.strip():
                    raise ValueError("empty procedure")
            except (OSError, ValueError) as exc:
                claim = write("claim", job=job)
                write("missing", attempt=claim["dispatch"], feature=spec["requires"],
                      impact=f"{job} not performed: {type(exc).__name__}")
                return None
        if not matches(source, spec["sha256"]):
            if "deadline" in spec:
                if wait:
                    continue
                write("wait", job=job, registration=f"local-input-{state['seq']}",
                      reason=f"waiting for {source.name}", until=spec["sha256"], deadline=str(spec["deadline"]))
            else:
                write("hold", job=job, reason="input missing or changed", until=spec["sha256"])
            return None
        require(not os.path.lexists(target), "output already exists")
        with tempfile.NamedTemporaryFile(dir=root, prefix=".delivery-", delete=False) as f:
            f.write(source.read_bytes())
            f.flush()
            os.fsync(f.fileno())
        stage = Path(f.name)
        require(matches(stage, spec["sha256"]), "source changed")
        proof = dict(playbook="not applicable (file delivery only)", why="create once", source=str(source),
                     artifact=str(target), steps=["expected SHA-256", "same staged file"])
        claim = write("claim", job=job, stage=stage.name, proof=proof)
        require(claim["dispatch"] is not None, "not a new claim")
        os.link(stage, target)
        verify_link(stage, target, spec["sha256"])
        print("created", target.name, file=sys.stderr, flush=True)
        write("report", attempt=claim["dispatch"], revision=spec["sha256"], stage=stage.name,
              effect="created", proof=proof)
        return None
    if wait and wait["job"] in plan:
        return "poll"
    return state


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("journal", type=Path)
    parser.add_argument("--start", type=Path)
    args = parser.parse_args()
    journal = args.journal.resolve()
    if args.start:
        request = json.loads(args.start.read_text())
        require(request["op"] == "start", "expected start")
        validate(request, journal)
        with locked(journal):
            return record(journal, request)
    while True:
        with locked(journal):
            result = advance(journal)
        if result == "poll":
            time.sleep(.15)
        elif result is not None:
            return result


if __name__ == "__main__":
    try:
        print(json.dumps(main(), ensure_ascii=False))
    except (KeyError, TypeError, AttributeError, ValueError, OSError) as exc:
        print("Held:", exc, file=sys.stderr)
        sys.exit(2)
