"""Run the installed CLI with an isolated simulated Orca. No real cards."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

def write(path, data):
    path.write_text(json.dumps(data))

def read(path):
    return json.loads(path.read_text())

def mock():
    h = Path(os.environ["HOME"])
    assert (h / "fixture").exists()
    args = sys.argv[1:]
    assert args[-3:] == ["--environment", "local", "--json"]
    def value(flag):
        return args[args.index(flag)+1]
    bots = read(h/"bots")
    current = os.environ["CURRENT"]
    if args[:2] == ["bot", "list"]:
        result = {"bots": [dict(b, self=b["id"] == current) for b in bots]}
    elif args[:3] == ["bot", "create", "--offer"]:
        assert current == "source"
        write(h/"offers", read(h/"offers")+[{"name":value("--name"), "purpose":value("--purpose"),"agent":value("--agent")}])
        result = {"offered": True}
    elif args[:3] == ["bot","item","add"]:
        assert current != "source"
        items = read(h/"items")
        items.append(dict(number=len(items)+1, title=value("--title"), description=value("--description"),
                          owner={"botId":current},chat={"kind":"home"},status=value("--status"),version=1))
        write(h/"items",items)
        result={"item":items[-1]}
    elif args[:3] == ["bot","item","list"]:
        result={"botId":current,"items":[i for i in read(h/"items") if i["owner"]["botId"]==current]}
    else:
        raise AssertionError(args)
    if os.getenv("DROP") in args:
        sys.exit(1)
    print(json.dumps({"ok":True,"result":result}))

if Path(sys.argv[0]).name == "orca":
    mock()
    sys.exit()

def fixture(h):
    (h/"fixture").touch()
    write(h/"bots",[dict(id="source",name="Source",agent="claude")])
    for key in ["offers","items"]:
        write(h/key,[])
    (h/"orca").write_text("#!/usr/bin/env python3\n"+Path(__file__).read_text())
    (h/"orca").chmod(0o700)
    subprocess.run(["git","init","-q",h/"shop"],check=True)

def accept(h, index):
    offer=read(h/"offers")[index]
    bot=dict(id="target"+str(index),name=offer["name"],agent=offer["agent"])
    folder=h/".orca"/"bots"/bot["id"]
    folder.mkdir(parents=True)
    write(folder/"bot.json",bot)
    (folder/"SOUL.md").write_text(offer["purpose"]+"\n")
    write(h/"bots",read(h/"bots")+[bot])
    return bot["id"],folder/"SOUL.md"

def verify(h, binary, plugin):
    fixture(h)
    def run(*args, current="source", drop="", fail=False):
        env=dict(os.environ,HOME=str(h),PATH=str(h)+":/usr/bin:/bin",PSTACK_ORCA_PLUGIN_ROOT=plugin,
                 CURRENT=current,DROP=drop)
        r=subprocess.run([binary,*args],env=env,capture_output=True,text=True)
        assert r.returncode==(2 if fail else 0),(args,r.stdout,r.stderr)
        if not fail:
            return json.loads(r.stdout)
    def create(key, mode):
        return ["create","--mode",mode,"--request",key,"--name",key,"--repo",str(h/"shop")]
    task="  read only\n'--mode project' $(echo unsafe)\n\n"
    (h/"task").write_text(task)
    first=create("First","standalone")
    for extra in [[],["--task"," "],["--unknown","x"],["--mode","project"],["--task","x","--task","y"]]:
        run(*first,*extra,fail=True)
    assert not read(h/"offers")
    first+=["--task-file",str(h/"task")]
    assert run(*first)["status"]=="offered"
    assert run(*first)["status"]=="unconfirmed"
    run("receive","--request","First",fail=True)
    assert len(read(h/"offers"))==1 and not read(h/"items")
    assert task not in read(h/"offers")[0]["purpose"]
    target,soul=accept(h,0)
    original=soul.read_text()
    soul.write_text(original.replace("shop","wrong"))
    run(*first,fail=True)
    soul.write_text(original)
    assert run(*first)["status"]=="confirmed"
    receive=["receive","--request","First"]
    run(*receive,fail=True)
    assert not read(h/"items")
    run(*receive,current=target,drop="add")
    assert run(*receive,current=target)["status"]=="already_received"
    assert run(*first)["status"]=="accepted"
    assert soul.read_text()==original
    assert json.loads(read(h/"items")[0]["description"])["task"]==task
    (h/"task").write_text("changed")
    run(*first,fail=True)
    empty=create("Empty","project")
    run(*empty)
    _,_=accept(h,1)
    assert run(*empty)["status"]=="confirmed" and len(read(h/"items"))==1
    for index,mode in [(2,"project"),(3,"standalone")]:
        key="Case"+str(index)
        args=create(key,mode)+["--task",task]
        run(*args,drop="create",fail=True)
        run(*args,fail=True)
        owner,_=accept(h,index)
        got=run("receive","--request",key,current=owner)
        assert got["status"]=="received" and got["task"]==task and got["target"]==owner
        assert run(*args)["item"]==index
    assert len(read(h/"offers"))==4 and len(read(h/"items"))==3
    print("fixture: no task before confirmation, three exact destination receipts, no duplicates")

if __name__=="__main__":
    with tempfile.TemporaryDirectory() as tmp:
        verify(Path(tmp).resolve(),*sys.argv[1:])
