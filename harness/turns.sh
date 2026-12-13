#!/bin/bash
# usage: turns.sh <agent> <n> [sleep_between]
SP=$(cd "$(dirname "$0")" && pwd)
A=$1; N=$2; GAP=${3:-0}; CTX=""
for i in $(seq 1 $N); do
  OUT=$($SP/a2a.sh $A "Say hello in five words." $CTX)
  CTX=$(echo "$OUT" | python3 -c "
import sys,json
t=sys.stdin.read(); j=t.rsplit('\nwall_s=',1)[0]
print(json.loads(j)['result']['task']['contextId'])")
  echo "$OUT" | python3 -c "
import sys,json
t=sys.stdin.read(); j,w=t.rsplit('\nwall_s=',1)
d=json.loads(j)['result']['task']
m=d['status']['message']['parts'][0]['text'] if d.get('status',{}).get('message') else ''
if not m and d.get('artifacts'): m=''.join(p.get('text','') for a in d['artifacts'] for p in a['parts'])
print('turn$i', m[:150], 'wall_s', w.strip())"
  [ "$GAP" != 0 ] && sleep $GAP
done
