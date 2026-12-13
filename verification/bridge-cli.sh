#!/bin/sh
set -eu
bin=${1:-}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
if test -z "$bin"; then
  bin="$tmp/pstack-orca"
  go build -o "$bin" ./cmd/pstack-orca
fi
run_bridge() { "$bin" bridge "$@"; }
export PATH="$tmp:$PATH" FAKE_ITEM="$tmp/item"
cat >"$tmp/orca" <<'PY'
#!/usr/bin/env python3
import fcntl, json, os, sys
args = sys.argv[1:]
assert args[:2] == ["bot", "item"] and args[3:5] == ["1", "--json"]
with open(os.environ["FAKE_ITEM"], "r+") as f:
    fcntl.flock(f, fcntl.LOCK_EX)
    item = json.load(f)
    if args[2] == "set":
        if int(args[args.index("--expected-version")+1]) != item["version"]:
            sys.exit(1)
        item["description"] = args[args.index("--description")+1]
        item["version"] += 1
        if "--status" in args:
            item["status"] = args[args.index("--status")+1]
        f.seek(0)
        json.dump(item, f)
        f.truncate()
    else:
        assert args[2] == "show"
    print(json.dumps({"ok": True, "result": {"item": item, "events": []}}))
PY
chmod +x "$tmp/orca"
export HOME="$tmp/home"
dir="$HOME/.orca/bots/fixture"
mkdir -p "$dir"
echo '{"name":"Fixture","id":"one"}' > "$dir/bot.json"
for cmd in init doctor; do
    if "$bin" "$cmd" >"$tmp/out" 2>&1; then exit 1; fi
    grep -Fx 'usage: pstack-orca create|receive|bridge|version' "$tmp/out"
done
echo '{"number":1,"status":"in_progress","version":1,"description":"search"}' >"$FAKE_ITEM"
soul="$dir/SOUL.md"
cp "$FAKE_ITEM" "$tmp/original"
repo="$tmp/target"
git init -q "$repo"
git init -q "$dir"
mkdir "$repo/sub"
cd "$dir"
cfg="$repo/.pstack-orca.toml"
printf '%s\n' '[human_gate]' prototype=false pr_open=false >.pstack-orca.toml
printf '%s\n' '<!-- pstack-orca:begin -->' pstack-orca.pr=on pstack-orca.pr=off pstack-orca.proto=off >"$soul"
cp "$soul" "$tmp/before"
for path in "$dir" "$repo/sub" "$tmp" .; do
    if run_bridge 1 1 start --repo "$path" >/dev/null 2>&1; then exit 1; fi
done
if run_bridge 1 1 start >/dev/null 2>&1; then exit 1; fi
ln -s "$dir/.pstack-orca.toml" "$cfg"
if run_bridge 1 1 start --repo "$repo" >/dev/null 2>&1; then exit 1; fi
rm "$cfg"
printf '%s\n' '[human_gate]' 'prototype="false"' >"$cfg"
if run_bridge 1 1 start --repo "$repo" on on >/dev/null 2>&1; then exit 1; fi
cmp "$tmp/original" "$FAKE_ITEM"
rm "$cfg"
run_bridge 1 1 start --repo "$repo" >/dev/null
python3 - "$FAKE_ITEM" <<'PYTEST'
import json,sys
r=json.loads(json.load(open(sys.argv[1]))["description"].split("pstack-orca/v1 ")[1])
assert r["Proto"] is True and r["PR"] is True
assert all("システム既定" in r[k] for k in ("ProtoReason","PRReason"))
PYTEST
if run_bridge 1 2 finish v1 >/dev/null 2>&1; then exit 1; fi
cp "$tmp/original" "$FAKE_ITEM"
printf '%s\n' '[human_gate]' prototype=false pr_open=true >"$cfg"
run_bridge 1 1 start --repo "$repo" auto off "no prototype preference" "local only" >/dev/null
echo 'invalid TOML' >"$cfg"
if run_bridge 1 2 start --repo "$repo" auto auto >/dev/null 2>&1; then exit 1; fi
run_bridge 1 2 claim edit >"$tmp/a" 2>/dev/null &
a=$!
run_bridge 1 2 claim edit >"$tmp/b" 2>/dev/null &
b=$!
wins=0
if wait "$a"; then wins=$((wins+1)); fi
if wait "$b"; then wins=$((wins+1)); fi
test "$wins" = 1
if run_bridge 1 3 claim edit >/dev/null 2>&1; then exit 1; fi
run_bridge 1 3 finish v1 >/dev/null
python3 - "$FAKE_ITEM" <<'PY'
import json, sys
item = json.load(open(sys.argv[1]))
assert item["status"] == "done" and item["version"] == 4
record = json.loads(item["description"].split("pstack-orca/v1 ")[1])
assert record["Proto"] is False and record["PR"] is False
assert record["ProtoReason"] == "no prototype preference (.pstack-orca.toml [human_gate].prototype)"
assert record["PRReason"] == "local only"
assert record["Claims"] == ["edit"] and record["Finished"] == "v1"
print("fixture: one claim, replay rejected, closed once")
PY
cmp "$soul" "$tmp/before"
