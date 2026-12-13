import json
import os
from unittest.mock import patch
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
BOT = ROOT / ".agents/skills/project-bot/bot.py"
REQUEST = dict(item=1, goal="fix addition", scope="calc.py", product="calculator",
               allow=["local edit"], forbid=["publish"], owner="owner",
               checks=["sum"], independent=True, global_defaults=dict(proto=False, pr=False),
               jobs={"research": [], "edit": ["proto"], "deliver": ["pr"]})
PROOF = dict(playbook="Bug fix", why="wrong sum", source="local SKILL.md",
             steps=["reproduce: 7-2=5", "fix: 7+2=9"], artifact="calc.py")


class Trial(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.path = Path(self.tmp.name) / "task.json"
        self.seq = 0

    def fake_orca(self, rows):
        root = Path(self.tmp.name)
        fixture = root / "orca"
        fixture.write_text('#!/bin/sh\ncat "$(dirname "$0")/item.json"\n')
        fixture.chmod(0o700)
        env = patch.dict(os.environ, PATH=f"{root}:{os.environ['PATH']}")
        env.start()
        self.addCleanup(env.stop)
        (root / "item.json").write_text(json.dumps(dict(result=dict(item=dict(number=1), events=rows))))

    def release(self):
        self.fake_orca([dict(id="fixture", actor=dict(kind="owner"),
                             data=dict(text="停止解除 " + self.state["stop_id"]))])
        self.send("resume", actor="owner", source="missing", reconciliation="none", reject=True)
        self.send("resume", actor="owner", source="fixture", reconciliation="confirmed")

    def send(self, op, reject=False, key=None, **data):
        event = dict(op=op, id=key or str(self.seq + 1), at=self.seq, **data)
        p = subprocess.run([sys.executable, str(BOT), str(self.path)],
                           input=json.dumps(event), capture_output=True, text=True)
        if reject:
            self.assertEqual(p.returncode, 2, p.stdout + p.stderr)
            return
        self.assertEqual(p.returncode, 0, p.stderr)
        self.state = json.loads(p.stdout)
        self.seq = self.state["seq"]
        return self.state

    def start(self, **kw):
        return self.send("start", **(REQUEST | kw))

    def test_delivery(self):
        self.start()
        self.assertEqual(self.send("claim", job="research", key="once")["dispatch"], "once")
        self.assertIsNone(self.send("claim", job="research", key="once")["dispatch"])
        self.assertEqual(self.seq, 2)
        self.send("claim", job="research", reject=True)
        self.send("report", attempt="once", proof={}, reject=True)
        self.send("report", attempt="once", proof=PROOF, revision="a")
        self.assertIn("edit", self.state["ready"])
        self.send("finish", reject=True)
        self.work("edit")
        self.work("deliver")
        self.verify()

    def work(self, job, revision="b"):
        self.send("claim", job=job)
        self.send("report", attempt=self.state["active"]["id"], revision=revision, proof=PROOF)

    def verify(self):
        result = dict(revision="b", result="calc.py", unperformed="publish", safety="local",
                      authorized=True, safe=True)
        self.send("finish", reject=True, **result)
        check = dict(revision="b", author="worker", verifier="other", passed=True,
                     condition="sum", evidence="check.py exit 0")
        for bad in [dict(revision="a"), dict(verifier="worker")]:
            self.send("check", reject=True, **(check | bad))
        self.send("check", **check)
        self.send("check", **(check | dict(passed=False)))
        self.send("finish", reject=True, **result)
        self.send("check", **check)
        self.send("finish", reject=True, **(result | dict(safe=False)))
        self.send("finish", **result)
        self.assertEqual(self.state["status"], "success")
        self.assertEqual(self.state["checks"]["sum"]["verifier"], "other")

    def test_matrix(self):
        for proto, pr in [(False, False), (False, True), (True, False), (True, True)]:
            with self.subTest(proto=proto, pr=pr):
                self.path = self.path.with_suffix(f".{proto}{pr}")
                self.seq = 0
                self.start(task=dict(proto=proto), project=dict(proto=True, pr=pr),
                           global_defaults=dict(proto=True, pr=True))
                self.assertEqual(self.state["gates"]["proto"], dict(enabled=proto, source="task"))
                self.assertEqual(self.state["gates"]["pr"], dict(enabled=pr, source="project"))
                self.assertEqual("edit" in self.state["ready"], not proto)
                self.assertEqual("deliver" in self.state["ready"], not pr)
                self.assertIn("research", self.state["ready"])
                self.send("stop")
                self.release()
                self.assertEqual(self.state["gates"]["proto"]["enabled"], proto)
                self.send("start", reject=True, **REQUEST)
                self.assertEqual(self.state["gates"]["pr"]["enabled"], pr)

    def test_mismatch(self):
        self.start(global_defaults={"pr": True},
                   alternatives={"pr": dict(target="report", agreement="agreed", when="ready", purpose="review")})
        self.assertEqual(self.state["needs"]["proto"], "setting unknown")
        self.assertEqual(self.state["ready"], ["research"])
        self.send("present", reject=True, **card("pr"))
        self.work("research")
        self.assertEqual(self.state["status"], "held")

    def test_alternative(self):
        self.start(global_defaults={"proto": False, "pr": True},
                   alternatives={"pr": dict(target="report", agreement="agreed", when="ready", purpose="review")})
        data = card("pr") | dict(alternative=True, target="report")
        self.send("present", reject=True, when="late", **data)
        self.send("present", when="ready", **data)
        self.assertIn("pr", self.state["needs"])
        self.assertIn("edit", self.state["ready"])

    def test_recovery(self):
        self.start()
        self.send("claim", job="research", key="first")
        self.send("unknown")
        self.assertEqual(self.state["status"], "unknown")
        self.send("claim", job="research", reject=True)
        self.send("stop")
        self.assertEqual(self.state["ready"], [])
        self.send("report", attempt="first", revision="a", proof=PROOF, reject=True)
        self.send("resume", actor="other", reject=True)
        self.release()
        self.send("retry", attempt="first", cause="bug", correction="fix", changed=True)
        self.send("claim", job="research", key="second")
        self.send("report", attempt="first", revision="a", proof=PROOF, reject=True)
        self.send("retry", attempt="second", cause="bug", correction="fix", changed=True)
        self.assertNotIn("research", self.state["ready"])
        self.send("claim", job="edit", key="third")
        self.send("missing", attempt="third", feature="pstack", impact="cannot verify")
        self.assertEqual(self.state["blocked"]["edit"]["feature"], "pstack")
        self.send("wait", reject=True, job="deliver", registration="", until="CI", reason="CI", deadline="tomorrow")
        self.send("wait", job="deliver", registration="w", until="green", reason="CI", deadline="tomorrow")
        self.assertEqual(self.state["status"], "waiting")
        self.send("wake", registration="w", evidence="green", satisfied=True)
        self.send("wake", registration="w", evidence="green", satisfied=True, reject=True)
        self.assertEqual(self.state["ready"], ["deliver"])
        self.send("failed", reason="missing", unperformed="review")
        self.assertEqual(self.state["status"], "failed")
        self.send("claim", job="deliver", reject=True)

    def test_cancel(self):
        self.start(task=dict(proto=True))
        self.send("cancelled", reason="withdrawn", unperformed="prototype")
        self.assertEqual(self.state["status"], "cancelled")


    def test_decisions(self):
        root = Path(self.tmp.name)
        self.fake_orca([])
        rows = []

        def reply(question, source, target, revision, label, actor="owner"):
            data = dict(ask=dict(context=f"{target} version {revision}"))
            rows.append(dict(id=question, actor=dict(kind="bot"), data=data))
            rows.append(dict(id=source, actor=dict(kind=actor), data=dict(answers=question, text=label)))
            (root / "item.json").write_text(json.dumps(dict(result=dict(item=dict(number=1), events=rows))))

        rev, location = subprocess.check_output(["sh", str(ROOT / "verification/local-request.sh")],
                                                text=True).splitlines()
        local = Path(location)
        self.assertIn(rev, (local / "request.txt").read_text())
        self.assertIn("+    return a + b", (local / "changes.diff").read_text())
        proto = root / "demo.py"
        proto.write_text("import sys\nprint(int(sys.argv[1])+int(sys.argv[2]))\n")
        self.assertEqual(subprocess.check_output([sys.executable, str(proto), "7", "2"]), b"9\n")
        self.start(task={"proto": True, "pr": True}, jobs={"research": [], "edit": ["proto"],
                   "deliver": ["pr", "edit"]})
        p = card("proto") | dict(target=str(proto), entry=str(proto))
        pr = card("pr", rev) | dict(url=(local / "request.txt").as_uri(),
                                  changes=(local / "changes.diff").read_text())
        self.send("present", reject=True, **pr)
        self.send("present", reject=True, **(p | dict(entry="")))
        self.send("present", key="p1", **p)
        self.work("research")
        self.assertEqual(self.state["status"], "held")
        answer = dict(card="p1", actor="owner", source="r1", gate="proto", revision="a",
                      decision="approve", target=str(proto))
        for label, actor in [("試作を承認", "bot"), ("多分", "owner")]:
            reply("p1", "r1", str(proto), "a", label, actor)
            self.send("answer", reject=True, **answer)
        reply("p1", "r2", str(proto), "a", "差し戻す")
        self.send("answer", **(answer | dict(source="r2", decision="return", feedback="show expression")))
        self.send("present", reject=True, **p)
        proto.write_text("import sys\na,b=map(int,sys.argv[1:])\nprint(f'{a}+{b}={a+b}')\n")
        self.assertEqual(subprocess.check_output([sys.executable, str(proto), "7", "2"]), b"7+2=9\n")
        self.send("present", key="p2", **(p | dict(revision="b")))
        self.send("answer", reject=True, **answer)
        reply("p2", "r3", str(proto), "b", "試作を承認")
        self.send("answer", **(answer | dict(card="p2", revision="b", source="r3")))
        self.assertEqual(self.state["ready"], ["edit"])
        self.work("edit", rev)
        self.send("present", key="pr1", **pr)
        self.assertNotIn("deliver", self.state["ready"])
        reply("pr1", "r4", "calc.py", rev, "本成果物を承認")
        self.send("answer", gate="pr", card="pr1", revision=rev, decision="approve",
                  actor="owner", source="r4", target="calc.py")
        self.assertEqual(self.state["ready"], ["deliver"])
        self.assertEqual(self.state["request"]["allow"], ["local edit"])
        self.send("present", key="p3", **(p | dict(revision="c")))
        self.assertEqual(self.state["approved"], {})
        self.assertNotIn("edit", self.state["done"])
        self.assertIn("research", self.state["done"])
        self.assertNotIn("deliver", self.state["ready"])

    def test_missing_permission(self):
        self.start(jobs={"edit": ["permission"], "research": []})
        self.send("claim", job="edit", reject=True)
        self.assertEqual(self.state["ready"], ["research"])

    def test_permission(self):
        self.start(jobs={"deliver": ["permission"], "research": []}, permission=dict(reason="owner", target="private", action="read", impact="local",
                                   revision="v1", label="許可する", question="q"))
        self.assertIn("permission", self.state["needs"])
        self.assertNotIn("deliver", self.state["ready"])
        self.assertIn("research", self.state["ready"])
        self.send("permission", operation={}, actor="owner", source="q", evidence="none", reject=True)

    def test_path_binding(self):
        import hashlib
        with tempfile.TemporaryDirectory(dir="/tmp") as folder:
            shown = Path(folder) / "demo file.py"
            shown.write_text("trial")
            revision = hashlib.sha256(shown.read_bytes()).hexdigest()
            target = str(shown.resolve())
            self.start(task={"proto": True})
            self.send("present", key="q", **(card("proto", revision) | {"target": target}))
            answer = dict(gate="proto", card="q", target=target, revision=revision,
                          actor="owner", source="a", decision="approve")

            def prompt(context):
                self.fake_orca([dict(id="q", actor=dict(kind="bot"), data=dict(ask=dict(context=context))),
                                dict(id="a", actor=dict(kind="owner"), data=dict(answers="q", text="試作を承認"))])

            for context in [f"{target}.bak {revision}", f"/prefix{target} {revision}",
                            f"{target} {revision}0", f"{target} old-version"]:
                prompt(context)
                self.send("answer", reject=True, **answer)
            prompt(f"対象 {shown} 版 {revision}。")
            shown.write_text("changed")
            self.send("answer", reject=True, **answer)
            shown.write_text("trial")
            self.send("answer", **answer)
            self.assertIn("proto", self.state["approved"])

    def test_wait_status(self):
        self.fake_orca([])
        link = dict(kind="automation", ref="w", active=True)
        event = dict(kind="wait_ended", actor={"kind": "orca"}, data={"id": "w", "runId": "run"})
        result = dict(item=dict(number=1, links=[link]), events=[])

        def expect(status, code):
            (Path(self.tmp.name) / "item.json").write_text(json.dumps(dict(result=result)))
            run = subprocess.run([sys.executable, str(BOT.with_name("wait_status.py")), "1", "w"],
                                 text=True, capture_output=True)
            self.assertEqual((run.stdout.strip(), run.returncode), (status, code))

        expect("active", 1)
        link["active"] = False
        expect("unknown", 2)
        result["events"].append(event)
        expect("ended", 0)
        result["item"]["links"].append(dict(kind="automation", ref="other", active=True))
        expect("active", 1)
        result["item"]["links"].remove(link)
        expect("unknown", 2)

    def test_concurrency(self):
        self.start()
        children = [subprocess.Popen([sys.executable, str(BOT), str(self.path)],
                                     stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.PIPE,
                                     text=True) for _ in range(2)]
        for proc in children:
            proc.stdin.write(json.dumps(dict(op="claim", job="research", at=1, id="once")))
            proc.stdin.close()
            proc.stdin = None
        outputs = [json.loads(proc.communicate()[0]) for proc in children]
        self.assertCountEqual([x["dispatch"] for x in outputs], [None, "once"])
        self.assertEqual([x["seq"] for x in outputs], [2, 2])


def card(gate, revision="a"):
    data = dict(gate=gate, target="calc.py", revision=revision, how="run", delta="none",
                rationale="sum", impact="local", unknowns="input errors", validation="test")
    if gate == "proto":
        return data | dict(entry="calc.py", mock="none", limits="ints")
    return data | dict(url="file:///local/request", changes="addition", tests="check.py")


if __name__ == "__main__":
    unittest.main(verbosity=2)
