#!/bin/bash
# usage: a2a.sh <agent> <text> [contextId]
A=$1; T=$2; C=$3
ID=$(python3 -c "import uuid;print(uuid.uuid4())")
BODY=$(python3 - "$T" "$ID" "$C" <<'PY'
import json,sys
t,i,c=sys.argv[1:4]
m={"messageId":i,"role":"ROLE_USER","parts":[{"text":t}]}
if c: m["contextId"]=c
print(json.dumps({"jsonrpc":"2.0","id":1,"method":"SendMessage","params":{"message":m}}))
PY
)
S=$(python3 -c "import time;print(time.time())")
curl -s -m 120 -X POST "http://localhost:18083/agents/<runtime-namespace>/$A" -H 'Content-Type: application/json' -H 'A2A-Version: 1.0' -H 'X-User-Id: default.lab' -d "$BODY"
python3 -c "import time;print('\nwall_s=%.2f'%(time.time()-$S))"
