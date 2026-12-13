#!/bin/sh
set -eu
dest=${1:?new absolute directory for an isolated Claude Code install}
case "$dest" in /*) ;; *) exit 2;; esac
umask 077
mkdir "$dest"
mkdir "$dest/bin"
ln -s "$(command -v claude)" "$dest/bin/claude"
checks=$(cd "$(dirname "$0")" && pwd -P)
cd "$dest"
env -i CHECKS="$checks" HOME="$dest" CLAUDE_CONFIG_DIR="$dest/.claude" CLAUDE_CODE_PLUGIN_PREFER_HTTPS=1 \
 PATH="$dest/bin:/usr/bin:/bin:/usr/sbin:/sbin" USER="$USER" TMPDIR="$dest/" LANG=en_US.UTF-8 sh -eu <<'CHECK'
if command -v go || command -v codex || test -d "$HOME/.agents/skills"; then exit 1; fi
claude plugin marketplace add ishii1648/pstack-orca
claude plugin install pstack-orca@pstack-orca
claude plugin list --json >list.json
root=$(python3 - <<'PY'
import json
from pathlib import Path
plugin, = [p for p in json.load(open("list.json")) if p["id"]=="pstack-orca@pstack-orca"]
assert plugin["enabled"] and plugin["version"]=="0.2.0"
root = Path(plugin["installPath"]).resolve()
assert Path.cwd() in root.parents
print(root)
PY
)
repo="$CLAUDE_CONFIG_DIR/plugins/marketplaces/pstack-orca"
test "$(git -C "$repo" remote get-url origin)" = https://github.com/ishii1648/pstack-orca.git
git -C "$repo" rev-parse HEAD
diff -qr -x .in_use "$repo/plugins/pstack-orca" "$root"
url=https://github.com/ishii1648/pstack-orca/releases/download/v0.2.0
file=pstack-orca-darwin-arm64
curl -fsSLO "$url/$file"
curl -fsSLO "$url/$file.sha256"
shasum -a 256 -c "$file.sha256"
file "$file" | grep 'Mach-O 64-bit executable arm64'
mkdir -p "$HOME/.local/bin"
bin="$HOME/.local/bin/pstack-orca"
install -m 755 "$file" "$bin"
test "$("$bin" version)" = 0.2.0
"$CHECKS/bridge-cli.sh" "$bin"
for skill in setup-project-bot poteto-mode; do test -s "$root/skills/$skill/SKILL.md"; done
printf '%s\n' "$root"
CHECK
