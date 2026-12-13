#!/bin/sh
set -eu
root=$(mktemp -d "${TMPDIR:-/tmp}/project-bot.XXXXXXXX")
cd "$root"
git init -q -b main
printf 'def add(a, b):\n    return a - b\n' > calc.py
printf 'from calc import add\nassert add(7, 2) == 9\nassert add(-1, 1) == 0\n' > check.py
git add calc.py check.py
git -c user.name=fixture -c user.email=fixture@example.invalid commit -qm baseline
pwd -P
