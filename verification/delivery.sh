#!/bin/sh
set -eu
: "${BOT:?path to bot.py}" "${STATE:?journal path}" "${ITEM:?Orca Item}" "${ROOT:?fixture path}"
send() {
    result=$(printf "%s" "$1" | python3 "$BOT" "$STATE")
    printf '%s' "$result" | jq '{seq,dispatch,status,ready,remaining,active}'
}
case "$1" in
start)
    send "$(jq -cn --argjson item "$ITEM" --arg scope "$ROOT" '{op:"start",id:"intake",at:0,item:$item,scope:$scope,owner:"owner",goal:"加算修正",product:"calc.py",allow:["calc.py 編集"],forbid:["外部操作"],checks:["sum"],independent:true,task:{proto:false,pr:false},final:"fix",jobs:{research:[],fix:["research","proto"]}}')"
    send '{"op":"claim","id":"first","at":1,"job":"research"}'
    ;;
continue)
    send "$(jq -cn --arg d "$2" --arg rev "$(git -C "$ROOT" rev-parse HEAD)" '{op:"report",at:2,id:$d,attempt:"first",revision:$rev,proof:{playbook:"Investigation",why:"原因調査",source:$d,artifact:"calc.py",steps:["check.py failed","a - b"]}}')"
    send '{"op":"claim","at":3,"id":"second","job":"fix"}'
    ;;
finish)
    cd "$ROOT"
    python3 -B check.py
    test "$(git status --short)" = " M calc.py"
    git diff
    rev=$(shasum -a 256 calc.py | awk '{print $1}')
    send "$(jq -cn --arg d "$2" --arg rev "$rev" '{op:"report",at:4,id:$d,attempt:"second",revision:$rev,proof:{playbook:"Bug fix",why:"誤演算",source:$d,artifact:"calc.py",steps:["再現","a + b","check.py exit 0"]}}')"
    send "$(jq -cn --arg rev "$rev" '{op:"check",at:5,id:"test",condition:"sum",revision:$rev,author:"worker",verifier:"parent",evidence:"check.py exit 0 and diff",passed:true}')"
    send "$(jq -cn --arg rev "$rev" '{op:"finish",at:6,id:"delivery",revision:$rev,result:"calc.py",unperformed:"外部操作なし",safety:"diff only calc.py",authorized:true,safe:true}')"
    ;;
*) exit 2 ;;
esac
