"""Run the installed CLI with an isolated simulated Orca. No real cards."""

import json
import os
import sqlite3
import subprocess
import sys
import tempfile
from pathlib import Path


def write(path, data):
    path.write_text(json.dumps(data))


def read(path):
    return json.loads(path.read_text())


def mock():
    h = Path(os.environ["HOME"])
    assert (h / "fixture").exists()
    args = sys.argv[1:]
    with (h / "calls").open("a") as log:
        print(*(args if args[:2] == ["bot", "list"] else args[:3]), file=log)
    if args[1:3] not in (["item", "show"], ["item", "set"]):
        assert args[-3:] == ["--environment", "local", "--json"]

    def value(flag):
        return args[args.index(flag) + 1]

    bots = read(h / "bots")
    current = os.environ["CURRENT"]
    if args[:2] == ["bot", "list"]:
        result = {"bots": [dict(b, self=b["id"] == current) for b in bots]}
    elif args[:2] == ["project", "list"]:
        result = {"projects": read(h / "projects")}
    elif args[:2] == ["project", "setups"]:
        assert value("--host") == "local"
        result = {"setups": read(h / "setups")}
    elif args[:2] == ["bot", "chats"]:
        result = dict(bot="Source", chats=[dict(self=True, home=os.getenv("DROP")!="home", homeOf="owner")])
    elif args[:3] == ["bot", "item", "add"]:
        if os.getenv("DROP") == "unknown":
            sys.exit(1)
        assert value("--status") == "in-progress"
        items = read(h / "items")
        items.append(
            {
                "number": len(items) + 1,
                "title": value("--title"),
                "description": value("--description"),
                "owner": {"botId": current},
                "chat": {"kind": "home"},
                "status": "in_progress",
                "version": 1,
            }
        )
        write(h / "items", items)
        result = {"item": items[-1]}
    elif args[:3] in (["bot", "item", "show"], ["bot", "item", "set"]):
        items = read(h / "items")
        (item,) = [
            i
            for i in items
            if i["number"] == int(args[3]) and i["owner"]["botId"] == current
        ]
        if args[2] == "set":
            assert item["version"] == int(value("--expected-version"))
            item["description"] = value("--description")
            item["version"] += 1
            if "--status" in args:
                item["status"] = value("--status")
            write(h / "items", items)
        result = {"item": item, "events": read(h / "events") if (h / "events").exists() else []}
    elif args[:3] == ["bot", "item", "list"]:
        if os.getenv("DROP") == "lookup":
            sys.exit(1)
        result = {
            "botId": current,
            "items": [i for i in read(h / "items") if i["owner"]["botId"] == current],
        }
    else:
        raise AssertionError(args)
    if os.getenv("DROP") in args:
        sys.exit(1)
    print(json.dumps({"ok": True, "result": result}))


if Path(sys.argv[0]).name == "orca":
    mock()
    sys.exit()


def fixture(h, agent):
    (h / "fixture").touch()
    write(h / "bots", [{"id": "source", "name": "Source", "agent": agent}])
    write(h / "items", [])
    (h / "orca").write_text("#!/usr/bin/env python3\n" + Path(__file__).read_text())
    (h / "orca").chmod(0o700)
    subprocess.run(["git", "init", "-q", h / "shop"], check=True)


def verify(h, binary, agent):
    fixture(h, agent)

    def environment(current, drop=""):
        return dict(
            os.environ,
            HOME=str(h),
            ORCA_USER_DATA_PATH=str(h / "profile"),
            PATH=str(h) + ":/usr/bin:/bin",
            CURRENT=current,
            DROP=drop,
            PSTACK_ORCA_BOT="other",
        )

    def run(*args, current="source", drop="", fail=False, cwd=None):
        r = subprocess.run(
            [binary, *args],
            env=environment(current, drop),
            cwd=cwd,
            capture_output=True,
            text=True,
            check=False,
        )
        assert r.returncode == (2 if fail else 0), (args, r.stdout, r.stderr)
        if fail:
            assert not r.stdout and r.stderr
            return r.stderr
        if args[3:4] == ("review",):
            return r.stdout
        return json.loads(r.stdout)

    task = "  inspect 'orders' $(date)\nnext line\n"
    def begin(key, repo=None):
        args = ["begin", key, task, "auto", "off", "default", "no PR"]
        if repo is not None:
            args += ["--repo", str(repo)]
        return args

    root = h / ".pstack-orca-requests"
    calls = h / "calls"
    for cmd in ["create", "receive"]:
        run(cmd, fail=True)
    assert not calls.exists()
    for current in ["shell", "project"]:
        for args in (["begin"], begin("outside", h / "shop")):
            calls.write_text("")
            assert "Bot Home" in run(*args, current=current, fail=True)
            assert calls.read_text().splitlines() == ["bot list --environment local --json"]
    run(*begin("side"), drop="home", fail=True)
    run(*begin("incomplete", h / "shop"), drop="lookup", fail=True)
    source = read(h / "bots")
    # Manual Home with a profile binding. A single unrelated checkout or a
    # skill project is never sufficient, even when running in that checkout.
    folder = h / ".orca" / "bots" / "manual"
    folder.mkdir(parents=True)
    write(folder / "bot.json", dict(source[0], skillProjects=["repo"]))
    (folder / "SOUL.md").write_text("See " + str(h / "shop"))
    profile = h / "profile"
    db = profile / "profiles" / "local-default" / "profile-state.db"
    db.parent.mkdir(parents=True)
    write(profile / "orca-profile-index.json", {"activeProfileId": "local-default"})

    def bind(bot_id, project_id=None):
        rows = [dict(b, hostId="local") for b in read(h / "bots")]
        if project_id:
            next(b for b in rows if b["id"] == bot_id)["projectId"] = project_id
        with sqlite3.connect(db) as conn:
            conn.execute("CREATE TABLE IF NOT EXISTS profile_state_documents "
                         "(domain TEXT PRIMARY KEY, domain_version INTEGER, payload TEXT)")
            conn.execute("REPLACE INTO profile_state_documents VALUES ('bots',1,?)",
                         (json.dumps(rows),))
        conn.close()

    project = dict(id="project", kind="git", sourceRepoIds=["repo"])
    setup = dict(projectId="project", repoId="repo", hostId="local",
                 kind="git", setupState="ready", path=str(h / "shop"))
    write(h / "projects", [project])
    write(h / "setups", [setup])
    bind("source")
    assert "--repo" in run(*begin("absent"), fail=True, cwd=h / "shop")
    bind("source", "project")
    for setups in ([], [setup, dict(setup, repoId="other")],
                   [dict(setup, setupState="error")], [dict(setup, hostId="remote")],
                   [dict(setup, kind="folder")], [dict(setup, path=str(folder))]):
        write(h / "setups", setups)
        assert "--repo" in run(*begin("bad"), fail=True, cwd=folder)
    write(h / "setups", [setup])
    for path in (folder, h / "missing", "relative"):
        assert "--repo" in run(*begin("invalid", path), fail=True, cwd=folder)
    cfg = h / "shop" / ".pstack-orca.toml"
    cfg.write_text("invalid TOML")
    run(*begin("invalid"), fail=True)
    assert not root.exists() and not read(h / "items")
    cfg.write_text("[human_gate]\nprototype=false\npr_open=true\n")
    original = (folder / "SOUL.md").read_bytes()
    first = run(*begin("one"), cwd=folder)
    assert first["created"] and first["item"] == 1 and first["repo"] == str(h / "shop")
    state = first["state"]
    assert not state["Proto"] and not state["PR"]
    assert "Reason" not in str(first) and "no PR" not in read(h / "items")[0]["description"]
    gates, = run("history")
    assert "prototype" in gates["ProtoReason"] and gates["PRReason"] == "no PR"
    assert gates["Item"] == 1 and gates["Request"] == "one"
    note = ["bridge", "1", "1", "note", "unit", "sha", "ms", "sensor", "positive", "verified"]
    assert run(*note) and run(*note)
    run(*note, "conflict", fail=True)
    run(*note[:4], "bad", *note[5:-1], "password=fake", fail=True)
    assert len(run("history")) == 2
    assert "sensor" not in str(read(h / "items"))
    run("bridge", "1", "1", "review", "proto", "url", "sha", "passed", "local", fail=True)
    body = json.loads(read(h / "items")[0]["description"].split("\n\npstack-orca/v1 ")[0])
    assert body["task"] == task and body["request"] == "one"
    cfg.write_text("invalid TOML")
    bind("source")
    again = run(*begin("one"))
    assert not again["created"] and again["state"] == state and again["repo"] == first["repo"]
    changed = begin("one")
    changed[2] = "different"
    run(*changed, fail=True)
    second = h / "second"
    subprocess.run(["git", "init", "-q", second], check=True)
    run(*begin("one", second), fail=True)
    assert run("history", "--repo", second) == []
    run("bridge", "1", "1", "claim", "check")
    run("bridge", "1", "2", "claim", "check", fail=True)
    run("bridge", "1", "2", "finish", "tested")
    assert run(*begin("one"))["status"] == "done"
    bind("source", "project")
    two = run(*begin("two", second), drop="add")
    assert not two["created"] and two["item"] == 2 and two["repo"] == str(second)
    assert not run(*begin("two"))["created"]
    preview = ["bridge", "2", "1", "review", "proto", "url", "sha", "passed", "local"]
    text = run(*preview)
    assert text.startswith("proto\nurl\nsha\n") and "passed" in text and "local" in text
    assert "no PR" not in text and "Reason" not in text
    run(*preview[:-1], "choice?", fail=True)
    events = [
        dict(id="q1", actor={"kind":"bot"}, data={"ask":{"context":text}}),
        dict(id="r1", actor={"kind":"owner"}, data={"answers":"q1","text":"差し戻す"}),
    ]
    write(h / "events", events)
    run("bridge", "2", "1", "present", "proto", "url", "sha", "q1")
    run("bridge", "2", "2", "answer", "proto", "r1")
    preview[2] = "3"
    run(*preview, fail=True)
    run("bridge", "2", "3", "finish", "sha", fail=True)
    run("bridge", "2", "3", "note", "fix", "sha2", "ms", "units", "device", "tested", "fixed label")
    preview[6] = "sha2"
    revised = run(*preview)
    assert "sha2" in revised and "device" not in revised
    events.extend([
        dict(id="q2", actor={"kind":"bot"}, data={"ask":{"context":revised}}),
        dict(id="r2", actor={"kind":"owner"}, data={"answers":"q2","text":"試作を承認"}),
    ])
    write(h / "events", events)
    run("bridge", "2", "3", "present", "proto", "url", "sha2", "q2")
    run("bridge", "2", "4", "answer", "proto", "r1", fail=True)
    run("bridge", "2", "4", "answer", "proto", "r2")
    run("bridge", "2", "5", "finish", "sha2")
    assert any(n.get("Correction") == "fixed label" for n in run("history", "--repo", second))
    assert all(n["Item"] == 1 for n in run("history"))
    run(*begin("unknown", second), drop="unknown", fail=True)
    run(*begin("unknown", second), fail=True)
    assert len(read(h / "items")) == 2
    procs = [subprocess.Popen([binary, *begin("race", second)], env=environment("source"),
                              stdout=subprocess.PIPE, stderr=subprocess.PIPE) for _ in range(2)]
    started = 0
    for proc in procs:
        out, err = proc.communicate(timeout=30)
        if proc.returncode == 0:
            started += int(json.loads(out)["created"])
        else:
            assert proc.returncode == 2 and err
    assert started == 1 and len(read(h / "items")) == 3
    assert (folder / "SOUL.md").read_bytes() == original
    assert all(line.startswith(("bot list ", "bot chats ", "bot item ", "project list ", "project setups "))
               for line in calls.read_text().splitlines())
    print(agent, "fixture: target, replay, claims, completion, lost response and concurrent begin passed")


if __name__ == "__main__":
    for product in ("claude", "codex"):
        with tempfile.TemporaryDirectory() as tmp:
            verify(Path(tmp).resolve(), sys.argv[1], product)
