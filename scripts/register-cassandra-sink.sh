#!/usr/bin/env bash
set -euo pipefail

curl -sS -X PUT \
  -H 'Content-Type: application/json' \
  --data-binary "$(jq -c '.config' connect/config/cassandra-sink.json)" \
  http://localhost:8083/connectors/cassandra-events-sink/config | jq .
