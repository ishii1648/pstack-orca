#!/bin/sh
set -eu
root=$(sh "$(dirname "$0")/fixture.sh")
cd "$root"
base=$(git rev-parse HEAD)
git checkout -qb fix
printf 'def add(a, b):\n    return a + b\n' > calc.py
python3 -B check.py
git add calc.py
git -c user.name=fixture -c user.email=fixture@example.invalid commit -qm 'fix addition'
git clone -q --bare . local.git
git request-pull "$base" "$root/local.git" fix > request.txt
git diff "$base" HEAD > changes.diff
git rev-parse HEAD
printf '%s\n' "$root"
