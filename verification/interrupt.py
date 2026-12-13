"""Black-box interruption tests. Only terminate children spawned by this test."""
import hashlib
import json
import os
import subprocess
import sys
import tempfile
import time
import unittest
from pathlib import Path

SKILL = Path(__file__).resolve().parents[1] / ".agents/skills/project-bot"
PROGRAM = SKILL / "local.py"
DEMO = b"import sys\nprint(sum(map(int, sys.argv[1:])))\n"
RESULT = b"42\n"


def digest(data):
    return hashlib.sha256(data).hexdigest()


class Recovery(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name).resolve()
        self.state = self.root / "item.json"
        self.config = self.root / "request.json"
        self.cmd = [sys.executable, "-B", str(PROGRAM), str(self.state)]
        self.audit = self.root / "links.log"
        (self.root / "sitecustomize.py").write_text("""
import os, sys
def observe(event, args):
    if event == "os.link":
        with open(os.environ["LINK_TRACE"], "a") as log:
            print(os.getpid(), os.path.basename(args[1]), file=log)
sys.addaudithook(observe)
""")
        self.env = dict(os.environ, PYTHONPATH=str(self.root), LINK_TRACE=str(self.audit))
        self.demo = self.root / "demo.py"
        self.output = self.root / "answer.txt"
        (self.root / "source.py").write_bytes(DEMO)
        self.request = dict(op="start", id="trial", item=1, owner="owner", at=0,
                            scope=str(self.root), goal="trial", product="answer.txt",
                            allow=["create:demo.py", "create:answer.txt"], forbid=["external"],
                            checks=["sum"], independent=False, final="answer",
                            project={"proto": True}, task={"proto": False}, global_defaults={"pr": False},
                            jobs={"trial": [], "answer": ["trial", "proto", "pr"]},
                            local={"trial": dict(source="source.py", sha256=digest(DEMO), target="demo.py"),
                                   "answer": dict(source="result.txt", sha256=digest(RESULT), target="answer.txt",
                                                  deadline=time.time() + 15)})

    def run_cli(self, *args):
        return json.loads(subprocess.check_output([*self.cmd, *args], text=True, env=self.env))

    def start(self):
        self.config.write_text(json.dumps(self.request))
        return self.run_cli("--start", str(self.config))

    def read(self):
        return json.loads(self.state.read_text())

    def child(self, args, **options):
        proc = subprocess.Popen(args, env=self.env, **options)
        def cleanup():
            if proc.poll() is None:
                proc.kill()
            proc.wait()
            if proc.stdout:
                proc.stdout.close()
        self.addCleanup(cleanup)
        return proc

    def until(self, test):
        deadline = time.monotonic() + 5
        while not test():
            if time.monotonic() >= deadline:
                self.fail("timed out waiting for observable effect")
            time.sleep(.02)

    def interrupt(self):
        self.start()
        read, write = os.pipe()
        self.addCleanup(os.close, read)
        self.addCleanup(os.close, write)
        os.set_blocking(write, False)
        try:
            while True:
                os.write(write, b"x" * 4096)
        except BlockingIOError:
            pass
        os.set_blocking(write, True)
        proc = self.child(self.cmd, stderr=write)
        self.until(self.demo.exists)
        self.assertIsNone(proc.poll())
        proc.kill()
        self.assertLess(proc.wait(timeout=5), 0)
        s = self.read()
        self.assertEqual(s["active"]["job"], "trial")
        self.assertNotIn("trial", s["done"])
        self.assertEqual(self.demo.read_bytes(), DEMO)
        self.interrupted_pid = proc.pid
        print("killed before receipt", proc.pid, s["seq"], self.demo.stat().st_ino)

    def test_kill_and_resume(self):
        self.interrupt()
        identity = self.demo.stat()
        self.request["task"] = {"proto": True, "pr": True}
        self.config.write_text(json.dumps(self.request))
        recovered = self.child(self.cmd, stdout=subprocess.PIPE, text=True)
        self.until(lambda: self.read()["status"] == "waiting")
        waiting = self.read()
        self.assertEqual(waiting["gates"]["proto"], {"enabled": False, "source": "task"})
        self.assertEqual(waiting["gates"]["pr"], {"enabled": False, "source": "global_defaults"})
        self.assertEqual(waiting["done"]["trial"]["effect"], "recovered")
        self.assertFalse(self.output.exists())
        print("resumed", recovered.pid, waiting["wait"]["reason"])
        job = self.child([sys.executable, "-B", "-c", """
from pathlib import Path
import subprocess, sys
data = subprocess.check_output([sys.executable, "-B", "demo.py", "17", "25"])
Path("partial").write_bytes(data)
Path("partial").rename("result.txt")
"""], cwd=self.root)
        self.assertEqual(job.wait(timeout=5), 0)
        out, _ = recovered.communicate(timeout=5)
        self.assertEqual(recovered.returncode, 0)
        final = json.loads(out)
        self.assertEqual(final["status"], "verify")
        self.assertEqual(final["done"]["answer"]["effect"], "created")
        self.assertEqual(self.output.read_bytes(), RESULT)
        self.assertTrue(os.path.samestat(identity, self.demo.stat()))
        print("external job", job.pid, "result", self.output.read_text().strip(), final["status"])
        original = self.state.read_bytes()
        late = dict(op="report", id="late", at=final["seq"], attempt=final["done"]["trial"]["attempt"])
        for event in [final["done"]["trial"], late]:
            p = subprocess.run([sys.executable, "-B", str(SKILL / "bot.py"), str(self.state)],
                               input=json.dumps(event), capture_output=True, text=True)
            self.assertEqual(p.returncode, 2 if event is late else 0)
        self.run_cli()
        self.assertEqual(original, self.state.read_bytes())
        self.assertTrue(os.path.samestat(identity, self.demo.stat()))
        self.assertEqual(self.demo.stat().st_nlink, 2)
        links = self.audit.read_text().splitlines()
        self.assertEqual(links, [f"{self.interrupted_pid} demo.py", f"{recovered.pid} answer.txt"])
        print("observed links", links)
        self.assertEqual(sum(row["op"] == "claim" for row in final["history"]), 2)

    def test_restart_wait(self):
        self.start()
        proc = self.child(self.cmd, stdout=subprocess.PIPE, text=True)
        self.until(lambda: self.read()["status"] == "waiting")
        registration = self.read()["wait"]["registration"]
        proc.terminate()
        self.assertLess(proc.wait(timeout=5), 0)
        self.request["global_defaults"]["pr"] = True
        self.config.write_text(json.dumps(self.request))
        result = subprocess.check_output([sys.executable, "-B", str(self.demo), "30", "12"])
        (self.root / "result.txt").write_bytes(result)
        state = self.run_cli()
        self.assertEqual(state["status"], "verify")
        self.assertEqual(self.output.read_bytes(), RESULT)
        self.assertEqual([e["registration"] for e in state["history"] if e["op"] in ("wait", "wake")],
                         [registration, registration])
        self.assertEqual(state["gates"]["pr"]["enabled"], False)

    def test_stop_while_waiting(self):
        self.start()
        proc = self.child(self.cmd, stdout=subprocess.PIPE, text=True)
        self.until(lambda: self.read()["status"] == "waiting")
        subprocess.check_output([sys.executable, "-B", str(SKILL / "bot.py"), str(self.state)],
                                input=b'{"op":"stop","id":"test-stop"}')
        (self.root / "result.txt").write_bytes(RESULT)
        self.assertEqual(json.loads(proc.communicate(timeout=5)[0])["status"], "stopped")
        self.assertFalse(self.output.exists())

    def test_wrong_external_result(self):
        self.request["local"]["answer"]["deadline"] = time.time() - 1
        (self.root / "result.txt").write_bytes(b"0")
        self.start()
        state = self.run_cli()
        self.assertEqual(state["status"], "held")
        self.assertIn("answer", state["blocked"])
        self.assertFalse(self.output.exists())

    def test_grant(self):
        self.request["forbid"].append("create:demo.py")
        with self.assertRaises(subprocess.CalledProcessError):
            self.start()
        self.assertFalse(self.state.exists())
        self.assertFalse(self.demo.exists())

    def test_replaced_output(self):
        self.interrupt()
        self.demo.rename(self.root / "moved")
        self.demo.write_bytes(DEMO)
        p = subprocess.run(self.cmd, capture_output=True)
        self.assertEqual(p.returncode, 2)
        self.assertFalse(self.output.exists())
        self.assertNotIn("trial", self.read()["done"])

    def test_missing_skill(self):
        self.request["local"]["trial"]["requires"] = "skills/poteto-mode/SKILL.md"
        self.start()
        state = self.run_cli()
        self.assertEqual(state["status"], "held")
        self.assertIn("SKILL.md", state["blocked"]["trial"]["feature"])
        self.assertFalse(self.demo.exists())
        self.assertNotIn("trial", state["done"])
        self.assertEqual(state["blocked"]["trial"]["impact"], "trial not performed: FileNotFoundError")

    def test_no_matching_pr(self):
        self.request["global_defaults"]["pr"] = True
        self.start()
        state = self.run_cli()
        self.assertEqual(state["remaining"]["answer"], ["pr"])
        self.assertEqual(state["status"], "held")
        self.assertEqual(subprocess.check_output([sys.executable, "-B", str(self.demo), "20", "22"]), RESULT)
        self.assertFalse(self.output.exists())
        self.assertEqual(state["approved"], {})


if __name__ == "__main__":
    unittest.main(verbosity=2)
