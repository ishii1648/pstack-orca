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
    elif args[:3] == ["bot", "create", "--offer"]:
        assert current == "source" or current.startswith("target")
        write(
            h / "offers",
            read(h / "offers")
            + [
                {
                    "name": value("--name"),
                    "purpose": value("--purpose"),
                    "agent": value("--agent"),
                }
            ],
        )
        result = {"offered": True}
    elif args[:3] == ["bot", "item", "add"]:
        assert current != "source"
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
        result = {"item": item, "events": []}
    elif args[:3] == ["bot", "item", "list"]:
        if os.getenv("DROP") == "receipt":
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
    for key in ["offers", "items"]:
        write(h / key, [])
    (h / "orca").write_text("#!/usr/bin/env python3\n" + Path(__file__).read_text())
    (h / "orca").chmod(0o700)
    subprocess.run(["git", "init", "-q", h / "shop"], check=True)


def accept(h, index):
    offer = read(h / "offers")[index]
    bot = {"id": "target" + str(index), "name": offer["name"], "agent": offer["agent"]}
    folder = h / ".orca" / "bots" / bot["id"]
    folder.mkdir(parents=True)
    write(folder / "bot.json", bot)
    (folder / "SOUL.md").write_text(offer["purpose"] + "\n")
    write(h / "bots", read(h / "bots") + [bot])
    return bot["id"], folder / "SOUL.md"


def verify(h, binary, plugin, agent):
    fixture(h, agent)

    def environment(current, drop=""):
        return dict(
            os.environ,
            HOME=str(h),
            ORCA_USER_DATA_PATH=str(h / "profile"),
            PATH=str(h) + ":/usr/bin:/bin",
            PSTACK_ORCA_PLUGIN_ROOT=plugin,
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
        return json.loads(r.stdout.split("\n\npstack-orca/v1 ")[-1])

    def create(key, mode):
        return [
            "create",
            "--mode",
            mode,
            "--request",
            key,
            "--name",
            key,
            "--repo",
            str(h / "shop"),
        ]

    # Outside a Bot, even malformed input and unreadable tasks fail at caller
    # detection. A fake git catches repository discovery before rejection.
    root = h / ".pstack-orca-handoffs"
    calls = h / "calls"
    git = h / "git"
    git.write_text('#!/bin/sh\necho git >> "$HOME/calls"\nexit 1\n')
    git.chmod(0o700)
    source = read(h / "bots")
    other = {"id": "other", "name": "Other", "agent": agent}
    for bots in ([], source, source + [other]):
        write(h / "bots", bots)
        for current in ("shell", "project"):
            env = environment(current)
            env.pop("PSTACK_ORCA_BOT")
            env.pop("ORCA_AGENT_SESSION_ID", None)
            if current == "project":
                env["ORCA_AGENT_SESSION_ID"] = "project-session"
            for selected in (None, "source"):
                if selected:
                    env["PSTACK_ORCA_BOT"] = selected
                for args in (
                    ["create", "--project"],
                    ["create", "task", "--repo", str(h / "shop")],
                    create("Outside", "standalone") + ["--task-file", str(h / "missing")],
                    ["create", "--invalid"],
                ):
                    calls.write_text("")
                    r = subprocess.run([binary, *args], env=env, cwd=h / "shop",
                                       capture_output=True, text=True, timeout=10)
                    assert r.returncode == 2 and not r.stdout and "existing active local Orca Bot Home" in r.stderr, r
                    assert calls.read_text().splitlines() == ["bot list --environment local --json"]
                    assert not root.exists()
    git.unlink()
    write(h / "bots", source)
    assert not read(h / "offers") and not read(h / "items")
    print(agent, "fixture: shell and Project rejected before input or handoff, 0/1/2 Bots")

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
    assert "--repo" in run("create", "text", fail=True, cwd=h / "shop")
    bind("source", "project")
    for setups in ([], [setup, dict(setup, repoId="other")],
                   [dict(setup, setupState="error")], [dict(setup, hostId="remote")],
                   [dict(setup, kind="folder")], [dict(setup, path=str(folder))]):
        write(h / "setups", setups)
        assert "--repo" in run("create", "--project", fail=True, cwd=folder)
    write(h / "setups", [setup])
    write(h / "projects", [dict(project, members=[{"repoId": "other"}])])
    assert "--repo" in run("create", "--project", "text", fail=True, cwd=folder)
    write(h / "projects", [project])
    for path in (folder, h / "missing", "relative"):
        assert "--repo" in run("create", "--project", "--repo", str(path), fail=True, cwd=folder)
    assert not root.exists() and not read(h / "offers")
    print(agent, "fixture: missing, unrelated, ambiguous and invalid targets fail before reservation")

    task = "  read only\n'--mode project' $(echo unsafe)\n\n"
    (h / "task").write_text(task)
    first = create("First", "standalone")
    for extra in [
        [],
        ["--task", " "],
        ["--unknown", "x"],
        ["--mode", "project"],
        ["--task", "x", "--task", "y"],
    ]:
        run(*first, *extra, fail=True)
    assert not read(h / "offers")
    first += ["--task-file", str(h / "task")]
    assert run(*first)["status"] == "offered"
    assert run(*first)["status"] == "unconfirmed"
    run("receive", "--request", "First", fail=True)
    assert len(read(h / "offers")) == 1 and not read(h / "items")
    assert task not in read(h / "offers")[0]["purpose"]
    target, soul = accept(h, 0)
    original = soul.read_text()
    soul.write_text(original.replace("shop", "wrong"))
    run(*first, fail=True)
    soul.write_text(original)
    assert run(*first)["status"] == "confirmed"
    receive = ["receive", "--request", "First"]
    run(*receive, fail=True)
    assert not read(h / "items")
    run(*receive, current=target, drop="add")
    assert run(*receive, current=target)["status"] == "already_received"
    assert run(*first)["status"] == "accepted"
    assert soul.read_text() == original
    assert json.loads(read(h / "items")[0]["description"])["task"] == task
    (h / "task").write_text("changed")
    run(*first, fail=True)
    empty = create("Empty", "project")
    run(*empty)
    accept(h, 1)
    assert run(*empty)["status"] == "confirmed" and len(read(h / "items")) == 1
    run(*create("Empty", "standalone"), "--task", task, fail=True)
    run(*create("First", "project"), fail=True)
    subprocess.run(["git", "init", "-q", h / "second"], check=True)
    for index, mode in [(2, "project"), (3, "standalone")]:
        key = "Case" + str(index)
        args = create(key, mode) + ["--task", task]
        if mode == "project":
            run(*args, fail=True)  # existing Project for shop
            args[args.index("--repo") + 1] = str(h / "second")
        run(*args, drop="create", fail=True)
        run(*args, fail=True)
        owner, _ = accept(h, index)
        got = run("receive", "--request", key, current=owner)
        assert (
            got["status"] == "received"
            and got["task"] == task
            and got["target"] == owner
        )
        assert run(*args)["item"] == index
        repo = Path(got["repo"])
        other = h / ("shop" if mode == "project" else "second")
        start = ["bridge", str(index), "1", "start", "--repo"]
        run(*start, str(other), current=owner, fail=True)
        (repo / ".pstack-orca.toml").write_text("[human_gate]\npr_open=false\n")
        record = run(*start, str(repo), current=owner)
        assert record["Proto"] is True and record["PR"] is False
    assert len(read(h / "offers")) == 4 and len(read(h / "items")) == 3
    run(
        "bridge",
        "1",
        "1",
        "start",
        "--repo", str(h / "shop"),
        "on",
        "on",
        "inspect demo",
        "review PR",
        current=target,
    )
    run("bridge", "1", "2", "finish", "without-approval", current=target, fail=True)
    assert read(h / "items")[0]["version"] == 2
    assert run(*receive, current=target)["status"] == "already_received"
    run(*create("Lost", "standalone"), "--task", task)
    owner, _ = accept(h, 4)
    run("receive", "--request", "Lost", current=owner, drop="receipt", fail=True)
    assert len(read(h / "items")) == 4
    got = run("receive", "--request", "Lost", current=owner)
    assert got["item"] == 4 and got["task"] == task and len(read(h / "items")) == 4
    run("bridge", "4", "1", "start", "--repo", got["repo"], "off", "off", "read only", "no PR", current=owner)
    assert (
        run("receive", "--request", "Lost", current=owner)["status"]
        == "already_received"
    )
    run("bridge", "4", "2", "finish", "report", current=owner)
    assert read(h / "items")[-1]["status"] == "done"
    assert len(read(h / "items")) == 4
    cancelled = create("Cancelled", "standalone") + ["--task", task]
    run(*cancelled)
    assert run(*cancelled)["status"] == "unconfirmed"
    run("receive", "--request", "Cancelled", current=owner, fail=True)
    assert len(read(h / "items")) == 4 and len(read(h / "offers")) == 6

    def race(args, current, expected):
        processes = [
            subprocess.Popen(
                [binary, *args],
                env=environment(current),
                stdout=subprocess.PIPE,
                stderr=subprocess.PIPE,
            )
            for _ in range(2)
        ]
        statuses = []
        for proc in processes:
            out, err = proc.communicate(timeout=30)
            if proc.returncode == 0:
                statuses.append(json.loads(out)["status"])
            else:
                assert proc.returncode == 2 and err
        assert statuses.count(expected) == 1

    race(create("Race", "standalone") + ["--task", task], "source", "offered")
    assert len(read(h / "offers")) == 7
    owner, _ = accept(h, 6)
    race(["receive", "--request", "Race"], owner, "received")
    assert len(read(h / "items")) == 5
    assert (
        run("receive", "--request", "Race", current=owner)["status"]
        == "already_received"
    )
    repo = h / "demo"
    subprocess.run(["git", "init", "-q", repo], check=True)
    short = ["create", "--repo", str(repo)]
    run(*short, fail=True)
    run(*short, " ", fail=True)
    run(*short, "--project", "--project", fail=True)
    write(h / "setups", [dict(setup, path=str(repo))])
    # An explicit commit destination must match both the registered Project
    # and git origin. A link alone or two declarations cannot select a repo.
    bind("source")
    url = "https://github.com/example/demo"
    write(h / "projects", [dict(project, gitRemoteIdentity={"canonicalKey": "github.com/example/demo"})])
    declaration = "- コミット先を " + url + " とする。"
    for text in [url, declaration, declaration + "\n" + declaration]:
        (folder / "SOUL.md").write_text(text)
        assert "--repo" in run("create", task, cwd=folder, fail=True)
    subprocess.run(["git", "-C", repo, "remote", "add", "origin", url + ".git"], check=True)
    (folder / "SOUL.md").write_text(declaration)
    offered = run("create", task, cwd=folder)
    (folder / "SOUL.md").write_text("manual")
    bind("source", "project")
    write(h / "projects", [project])
    key = offered["request"]
    assert offered["status"] == "offered" and len(read(h / "offers")) == 8
    assert run(*short, task)["status"] == "unconfirmed"
    # A pre-upgrade relay request stays reserved and cannot be reissued.
    legacy = read(root / (key + ".json"))
    legacy["Phase"] = "routing"
    legacy["Request"].update(ID="Legacy", Name="Legacy")
    write(root / "Legacy.json", legacy)
    before = {p.name: p.read_bytes() for p in root.iterdir()}
    run("offer", "--request", "Legacy", fail=True)
    args = create("Legacy", "standalone")
    args[-1] = str(repo)
    run(*args, "--task", task, fail=True)
    run(*short, task, current="shell", fail=True)
    assert before == {p.name: p.read_bytes() for p in root.iterdir()}
    assert len(read(h / "offers")) == 8
    owner, _ = accept(h, 7)
    assert run("receive", "--request", key, current=owner)["task"] == task
    assert run(*short, task)["status"] == "accepted"
    # A conflicting binding cannot override an explicit --repo.
    write(h / "setups", [setup])
    assert run(*short, task, "--request", "another")["status"] == "offered"
    assert read(root / "another.json")["Request"]["Repo"] == str(repo)
    write(h / "setups", [dict(setup, path=str(repo))])
    race(["create", "--project"], "source", "offered")
    run_id, = [p.stem for p in root.glob("*.json") if read(p)["Request"]["Name"] == "demo"]
    assert read(h / "offers")[9]["name"] == "demo"
    assert "receive" not in read(h / "offers")[9]["purpose"]
    no_task, _ = accept(h, 9)
    assert not read(root / (run_id + ".json"))["Target"]
    run(*short, "--project", task, fail=True)
    other = h / "other" / "demo"
    subprocess.run(["git", "init", "-q", other], check=True)
    run("create", "--project", "--repo", str(other), fail=True)
    first_task = ["create", "--project", task, "--repo", str(h / "third")]
    subprocess.run(["git", "init", "-q", h / "third"], check=True)
    write(h / "setups", [dict(setup, path=str(h / "third"))])
    key = run("create", "--project", task, cwd=folder)["request"]
    owner, _ = accept(h, 10)
    assert run("receive", "--request", key, current=owner)["task"] == task
    assert run(*first_task)["status"] == "accepted"
    assert len(read(h / "items")) == 7 and len(read(h / "offers")) == 11
    # Both a received Bot and a newly created no-task Project can originate a
    # Standalone. Only the former has a recorded target ID at this point.
    for current, expected in [(owner, h / "third"), (no_task, repo)]:
        bind(current)
        bot_home = h / ".orca" / "bots" / current
        next_task = "follow-up " + current
        reply = run("create", next_task, current=current, cwd=bot_home)
        assert reply["status"] == "offered"
        assert run("create", next_task, "--repo", str(expected),
                   current=current)["status"] == "unconfirmed"
        before = {p.name: p.read_bytes() for p in root.iterdir()}
        bind(current, "project")
        write(h / "setups", [setup])
        assert "--repo" in run("create", "conflict", current=current, fail=True)
        assert before == {p.name: p.read_bytes() for p in root.iterdir()}
    assert run(*short, "--project")["status"] == "confirmed"
    assert len(read(h / "offers")) == 13
    assert all(line.startswith(("bot list ", "bot create --offer", "bot item ", "project list ", "project setups "))
               for line in calls.read_text().splitlines())
    print(agent, "fixture: short/explicit Project and Standalone, seven Items, concurrent replay safe")


if __name__ == "__main__":
    for agent in ("claude", "codex"):
        with tempfile.TemporaryDirectory() as tmp:
            verify(Path(tmp).resolve(), *sys.argv[1:], agent)
