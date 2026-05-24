#!/usr/bin/env bash
set -euo pipefail

deadline=$((SECONDS + 600))

until docker exec demo-cassandra timeout 20 cqlsh localhost 9042 -e 'DESCRIBE KEYSPACES' >/dev/null 2>&1; do
  if (( SECONDS > deadline )); then
    echo "Timed out waiting for Cassandra CQL. Run: docker compose logs cassandra" >&2
    exit 1
  fi
  sleep 5
done

docker exec demo-cassandra timeout 20 cqlsh localhost 9042 -e "CREATE KEYSPACE IF NOT EXISTS demo WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};"
docker exec demo-cassandra timeout 20 cqlsh localhost 9042 -e "CREATE TABLE IF NOT EXISTS demo.events (event_id uuid PRIMARY KEY, customer_id uuid, event_time timestamp, amount decimal, status text, payload text);"
