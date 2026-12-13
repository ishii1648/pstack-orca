#!/bin/sh
set -eu
source=${1:?path to cursor/plugins}
package=${2:-plugins/pstack-orca}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git -C "$source" archive -o "$tmp/tree.tar" d618077ddf2fa8e8f35e0616b18c8692677a4efb pstack/LICENSE pstack/README.md pstack/skills pstack/agents pstack/docs
tar xf "$tmp/tree.tar" -C "$tmp"
diff -r "$tmp/pstack" "$package/pstack"
(cd "$tmp/pstack" && find . -type f -perm -100 | sort) >"$tmp/executable"
(cd "$package/pstack" && find . -type f -perm -100 | sort) | diff "$tmp/executable" -
