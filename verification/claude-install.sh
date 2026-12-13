#!/bin/sh
set -eu
dest=${1:?new absolute directory for an isolated Claude Code install}
case "$dest" in /*) ;; *) exit 2;; esac
umask 077
mkdir "$dest"
mkdir "$dest/bin"
ln -s "$(command -v claude)" "$dest/bin/claude"
ln -s "$(go env GOROOT)/bin/go" "$dest/bin/go"
cd "$dest"
env -i HOME="$dest" CLAUDE_CONFIG_DIR="$dest/.claude" CLAUDE_CODE_PLUGIN_PREFER_HTTPS=1 \
 PATH="$dest/bin:/usr/bin:/bin:/usr/sbin:/sbin" USER="$USER" TMPDIR="$dest/" LANG=en_US.UTF-8 sh -eu <<'CHECK'
if command -v codex || test -d "$HOME/.agents/skills"; then exit 1; fi
claude plugin marketplace add ishii1648/pstack-orca
claude plugin install pstack-orca@pstack-orca
claude plugin list --json >list.json
root=$(python3 - <<'PY'
import json
from pathlib import Path
plugin, = [p for p in json.load(open("list.json")) if p["id"]=="pstack-orca@pstack-orca"]
assert plugin["enabled"] and plugin["version"]=="0.1.2"
root = Path(plugin["installPath"]).resolve()
assert Path.cwd() in root.parents
print(root)
PY
)
repo="$CLAUDE_CONFIG_DIR/plugins/marketplaces/pstack-orca"
test "$(git -C "$repo" remote get-url origin)" = https://github.com/ishii1648/pstack-orca.git
git -C "$repo" rev-parse HEAD
diff -qr -x .in_use "$repo/plugins/pstack-orca" "$root"
go -C "$root" test -count=1 ./...
go -C "$root" build -o "$HOME/bin/bridge" ./cmd/bridge
if bridge 2>usage; then exit 1; fi
grep -q 'usage: bridge NUMBER VERSION' usage
printf '%s\n' "$root"
CHECK
