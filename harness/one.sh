#!/bin/bash
# usage: one.sh <agent> <text> [ctx]  -> prints: ctx|wall|text
SP=$(cd "$(dirname "$0")" && pwd)
OUT=$($SP/a2a.sh "$1" "$2" $3)
echo "$OUT" | python3 -c "
import sys,json
t=sys.stdin.read(); j,w=t.rsplit('\nwall_s=',1)
try:
    d=json.loads(j)['result']['task']; m=d['status']['message']['parts'][0]['text'] if d.get('status',{}).get('message') else ''
    if not m: m=''.join(p.get('text','') for a in d.get('artifacts',[]) for p in a['parts'])
    print(d['contextId']+'|'+w.strip()+'|'+m.replace('\n',' '))
except Exception: print('||ERR '+j[:300])"
