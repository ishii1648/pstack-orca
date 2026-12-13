"""One trusted Orca coordinator writes one private task journal."""
from contextlib import contextmanager
import fcntl
import hashlib
import json
import os
import re
import subprocess
import sys
import tempfile
from pathlib import Path

GATES = ("proto", "pr")
TERMINAL = ("success", "failed", "cancelled")


def require(condition, message):
    if not condition:
        raise ValueError(message)


def fields(record, names):
    for name in names.split():
        value = record[name]
        require(isinstance(value, str) and value.strip(), name)


def start(e):
    fields(e, "goal scope product owner")
    require(type(e["item"]) is int and e["item"] > 0 and e["owner"] == "owner", "Orca Item")
    for k in ("allow", "forbid", "checks"):
        require(isinstance(e[k], list) and all(isinstance(x, str) and x.strip() for x in e[k]), k)
    require(e["checks"] and type(e["independent"]) is bool, "checks/independent")
    require(isinstance(e["jobs"], dict) and e["jobs"], "jobs")
    gates = {}
    for gate in GATES:
        for source in ("task", "project", "global_defaults"):
            layer = e.get(source, {})
            require(isinstance(layer, dict) and layer.keys() <= set(GATES), "settings")
            if gate in layer:
                require(type(layer[gate]) is bool, gate)
                gates[gate] = dict(enabled=layer[gate], source=source)
                break
        else:
            gates[gate] = dict(enabled=None, source="unknown")
    for name, deps in e["jobs"].items():
        require(name.strip() and isinstance(deps, list) and
                set(deps) <= set(GATES) | set(e["jobs"]) | {"permission"}, "dependencies")
        require(name not in (*GATES, "permission") and name not in deps, "job")
    final = e.get("final", next(reversed(e["jobs"])))
    require(final in e["jobs"], "final job")
    if e.get("permission"):
        fields(e["permission"], "reason target action impact revision question label")
        require(e["permission"]["label"] in ("複製を許可", "許可する", "実施済み"), "positive option")
    for gate, alt in e.get("alternatives", {}).items():
        require(gate in GATES, "gate")
        fields(alt, "agreement target when purpose")
    return dict(request=e, final=final, gates=gates, history=[], done={}, blocked={}, approved={},
                cards={}, attempts={}, checks={}, status="running", seq=0)


def refresh(s):
    needs = {g: "setting unknown" if v["enabled"] is None else "presentation/approval"
             for g, v in s["gates"].items() if v["enabled"] is not False and g not in s["approved"]}
    if s["request"].get("permission") and not s.get("receipt"):
        needs["permission"] = s["request"]["permission"]
    elif not s["request"].get("permission") and any("permission" in deps for deps in s["request"]["jobs"].values()):
        needs["permission"] = "operation unknown"
    pending = {j: deps for j, deps in s["request"]["jobs"].items() if j not in s["done"]}
    s["remaining"] = {j: [d for d in deps if d in needs or d in pending] for j, deps in pending.items()}
    s["needs"] = needs
    ready = [j for j, deps in s["remaining"].items() if not deps and j not in s["blocked"]]
    if s["status"] not in (*TERMINAL, "stopped", "unknown"):
        busy = s.get("active")
        if busy or ready:
            s["status"] = "running"
        elif s["blocked"] or needs:
            s["status"] = "waiting" if s.get("wait") else "held"
        elif pending:
            s["status"] = "held"
        else:
            s["status"] = "verify"
    s["ready"] = ready if s["status"] == "running" and not s.get("active") else []


def invalidate(s, roots):
    affected = set(roots)
    while True:
        more = {j for j, deps in s["request"]["jobs"].items() if affected.intersection(deps)}
        if more <= affected:
            break
        affected.update(more)
    for j in affected:
        s["done"].pop(j, None)
        s["cards"].pop(j, None)
        s["approved"].pop(j, None)
    s["checks"].clear()


def present(s, e):
    g = e["gate"]
    require(s["gates"][g]["enabled"] is True, "disabled or unknown")
    require(g != "pr" or "proto" not in s["needs"], "prototype first")
    fields(e, "target revision how delta rationale impact unknowns validation")
    if e.get("alternative"):
        alt = s["request"]["alternatives"][g]
        require((e["target"], e["when"]) == (alt["target"], alt["when"]), "alternative")
    elif g == "proto":
        fields(e, "entry mock limits")
    else:
        fields(e, "url changes tests")
    old = s.get("returned", {}).get(g, {})
    require((old.get("target"), old.get("revision")) != (e["target"], e["revision"]), "retest a new version")
    if g in s["cards"]:
        invalidate(s, GATES[GATES.index(g):])
    s["cards"][g] = e


def item_events(s):
    item = s["request"]["item"]
    raw = subprocess.check_output(["orca", "bot", "item", "show", str(item), "--json"], timeout=15)
    result = json.loads(raw)["result"]
    require(result["item"]["number"] == item, "item mismatch")
    return {row["id"]: row for row in result["events"]}


def presentation_matches(context, target, revision):
    def contains(value):
        return re.search(r"(?:^|[\s「（、。])" + re.escape(value) + r"(?=$|[\s」）、。])", context) is not None

    if not contains(revision):
        return False
    exact = contains(target)
    if not target.startswith(("/tmp/", "/private/tmp/")) or not re.fullmatch("[0-9a-f]{64}", revision):
        return exact
    path = Path(target)
    if not path.is_file() or path.is_symlink() or hashlib.sha256(path.read_bytes()).hexdigest() != revision:
        return False
    if exact:
        return True
    if Path("/tmp").resolve() != Path("/private/tmp"):
        return False
    alias = target.removeprefix("/private") if target.startswith("/private/tmp/") else "/private" + target
    return contains(alias) and path.samefile(alias)


def owner_reply(s, e, question, label, target, revision):
    events = item_events(s)
    prompt = events[question]
    answer = events[e["source"]]
    context = prompt["data"]["ask"]["context"]
    require(prompt["actor"]["kind"] == "bot" and presentation_matches(context, target, revision), "presentation")
    require(answer["actor"]["kind"] == "owner" and answer["data"]["answers"] == question
            and answer["data"]["text"] == label, "owner reply")
    require(not any(row.get("source") == e["source"] for row in s["history"]), "used reply")


def apply(s, e):
    op = e["op"]
    require(s["status"] not in TERMINAL, "closed")
    if op == "stop":
        s["stop_id"] = e["id"]
        s["status"] = "stopped"
        return
    if op == "resume":
        require(s["status"] == "stopped" and e["actor"] == s["request"]["owner"], "release")
        fields(e, "source reconciliation")
        release = item_events(s)[e["source"]]
        require(release["actor"]["kind"] == "owner" and
                release["data"]["text"] == "停止解除 " + s["stop_id"], "owner release")
        s["status"] = "unknown" if s.get("active") else "running"
        return
    require(s["status"] != "stopped", "stopped")
    if op in ("failed", "cancelled"):
        fields(e, "reason unperformed")
        s["status"] = op
    elif op == "claim":
        require(e["job"] in s["ready"], "not ready")
        s["active"] = e
    elif op == "unknown":
        require(s.get("active"), "no attempt")
        s["status"] = "unknown"
    elif op in ("report", "retry", "missing"):
        attempt = s["active"]
        require(e["attempt"] == attempt["id"], "stale attempt")
        job = attempt["job"]
        if op == "report":
            proof = e["proof"]
            fields(proof, "playbook why source artifact")
            fields(e, "revision")
            require(isinstance(proof["steps"], list) and proof["steps"] and
                    all(isinstance(v, str) and v.strip() for v in proof["steps"]), "evidence")
            s["done"][job] = e
            s["checks"].clear()
        elif op == "retry":
            fields(e, "cause correction")
            count = s["attempts"].get(job, 0)
            if count >= 1 or e["changed"] is not True:
                s["blocked"][job] = "retry stopped: " + e["cause"]
            s["attempts"][job] = count + 1
        else:
            fields(e, "feature impact")
            s["blocked"][job] = e
        s.pop("active")
        s["status"] = "running"
    elif op == "hold":
        fields(e, "reason until")
        require(e["job"] in s["ready"], "not ready")
        s["blocked"][e["job"]] = e
    elif op == "wait":
        fields(e, "registration until reason deadline")
        require(not s.get("wait") and e["job"] in s["ready"], "not ready")
        s["wait"] = e
        s["blocked"][e["job"]] = e
    elif op == "wake":
        require(e["registration"] == s["wait"]["registration"], "wrong wait")
        fields(e, "evidence")
        job = s.pop("wait")["job"]
        if e["satisfied"] is True:
            del s["blocked"][job]
        else:
            s["blocked"][job] = "condition unconfirmed"
    elif op == "unblock":
        fields(e, "evidence")
        require(e["job"] in s["blocked"] and e["job"] != s.get("wait", {}).get("job"), "not held")
        del s["blocked"][e["job"]]
    elif op == "revise":
        fields(e, "reason")
        require(not s.get("active") and e["job"] in s["done"], "not settled")
        invalidate(s, [e["job"], *GATES[GATES.index(e["from_gate"]):]])
    elif op == "present":
        require(not s.get("active"), "settle active work before changing cards")
        present(s, e)
    elif op == "answer":
        g = e["gate"]
        card = s["cards"][g]
        fields(e, "source")
        require(g not in s["approved"] and e["actor"] == s["request"]["owner"] and
                e["card"] == card["id"] and e["target"] == card["target"] and
                e["revision"] == card["revision"], "wrong answer")
        label = {"approve": "試作を承認" if g == "proto" else "本成果物を承認", "return": "差し戻す"}
        owner_reply(s, e, card["id"], label[e["decision"]], card["target"], card["revision"])
        if e["decision"] == "return":
            fields(e, "feedback")
            s.setdefault("returned", {})[g] = card
            invalidate(s, GATES[GATES.index(g):])
        else:
            require(e["decision"] == "approve", "ambiguous")
            s["approved"][g] = e
    elif op == "permission":
        fields(e, "source evidence")
        require(s["request"].get("permission") and e["actor"] == s["request"]["owner"]
                and e["operation"] == s["request"]["permission"], "wrong permission")
        operation = e["operation"]
        owner_reply(s, e, operation["question"], operation["label"], operation["target"], operation["revision"])
        s["receipt"] = e
    elif op == "check":
        require(s["status"] == "verify" and e["condition"] in s["request"]["checks"], "not verifiable")
        fields(e, "revision evidence author verifier")
        require(type(e["passed"]) is bool and e["revision"] == s["done"][s["final"]]["revision"], "wrong version")
        require(not e["passed"] or not s["request"]["independent"] or e["author"] != e["verifier"], "self review")
        s["checks"][e["condition"]] = e
    elif op == "finish":
        fields(e, "revision result unperformed safety")
        require(s["status"] == "verify" and all(
            s["checks"].get(c, {}).get("passed") is True and s["checks"][c]["revision"] == e["revision"]
            for c in s["request"]["checks"]), "incomplete")
        require(e["authorized"] is True and e["safe"] is True, "authority")
        if "proto" in s["cards"] and s["request"].get("prototype_only"):
            require(s["cards"]["proto"]["revision"] == e["revision"], "prototype changed")
        if "pr" in s["cards"]:
            require(s["cards"]["pr"]["revision"] == e["revision"], "PR changed")
        s["status"] = "success"
        s["result"] = e
    else:
        raise ValueError("unknown operation")


@contextmanager
def locked(path):
    with open(str(path) + ".lock", "a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX)
        yield


def update(path, event):
    with locked(path):
        return record(path, event)


def record(path, event):
    state = json.loads(path.read_text()) if path.exists() else None
    if event.get("op") == "show":
        require(state, "no task")
        return state | {"dispatch": None}
    fields(event, "id op")
    if state:
        for old in state["history"]:
            if old["id"] == event["id"]:
                require({k:v for k,v in old.items() if k != "at"} ==
                        {k:v for k,v in event.items() if k != "at"}, "conflicting replay")
                return state | {"dispatch": None}
    require(event["op"] == "stop" or event["at"] == (state or {}).get("seq", 0), "reload")
    if state:
        apply(state, event)
    else:
        require(event["op"] == "start", "start first")
        state = start(event)
    state["history"].append(event)
    state["seq"] += 1
    refresh(state)
    with tempfile.NamedTemporaryFile(dir=path.parent, mode="w", delete=False) as f:
        json.dump(state, f, ensure_ascii=False)
        f.flush()
        os.fsync(f.fileno())
    os.replace(f.name, path)
    return state | {"dispatch": event["id"] if event["op"] == "claim" else None}


if __name__ == "__main__":
    try:
        print(json.dumps(update(Path(sys.argv[1]), json.load(sys.stdin)), ensure_ascii=False))
    except (ValueError, KeyError, TypeError, AttributeError, IndexError, OSError, subprocess.SubprocessError) as exc:
        print("Rejected:", exc, file=sys.stderr)
        sys.exit(2)
