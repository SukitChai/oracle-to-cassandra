# Oracle CDC to Kafka to Cassandra Demo

This demo writes load into Oracle, captures Oracle CDC changes with Debezium, publishes them to Kafka, and sinks the same logical rows into Cassandra.

The pipeline is asynchronous:

```text
Go load generator/API -> Oracle table -> Debezium Oracle -> Kafka -> DataStax Cassandra sink -> Cassandra
```

Kafka UI runs at <http://localhost:8080>.

## Requirements

- Docker Desktop or Docker Engine with Compose v2
- Go 1.22+
- `curl` and `jq`
- At least 8 GB RAM available to Docker. Oracle + Cassandra + Kafka are heavy for a laptop.
- The checked-in Compose file is capped for a small Docker Desktop VM. For load testing, raise Docker memory and then raise the service heap/memory settings.

## Run

```bash
make up
make init
make load RPS=1000 DURATION=60s
make oracle-count
make cassandra-count
make kafka-lag
```

Use the `make` targets for startup order. `make up` starts Oracle, Cassandra, Kafka, and Kafka UI. `make init` creates the Cassandra target table, enables Oracle LogMiner prerequisites, starts Kafka Connect and the API, then registers the Oracle source and Cassandra sink connectors.

Useful ports:

- Oracle: `localhost:1521`, service `FREEPDB1`, user/password `demo/demo`
- Cassandra: `localhost:9042`
- Kafka external listener: `localhost:19092`
- Kafka UI: `localhost:8080`
- Kafka Connect REST: `localhost:8083`
- Insert API: `localhost:8088`

## Insert API

The API inserts one random Oracle row per request:

```bash
make api
curl -X POST http://localhost:8088/events
curl http://localhost:8088/healthz
```

Use `autocannon` against the API:

```bash
autocannon -m POST -c 100 -d 30 http://localhost:8088/events
```

Watch downstream catch-up separately:

```bash
make kafka-lag
make oracle-count
make cassandra-count
docker compose exec -T connect curl -sS http://localhost:8083/connectors/oracle-events-source/status | jq .
docker compose exec -T connect curl -sS http://localhost:8083/connectors/cassandra-events-sink/status | jq .
```

## Schema

Oracle source table:

```sql
CREATE TABLE events (
  event_id VARCHAR2(36) PRIMARY KEY,
  customer_id VARCHAR2(36),
  event_time TIMESTAMP,
  amount NUMBER(18, 2),
  status VARCHAR2(32),
  payload CLOB
);
```

Cassandra target table:

```sql
CREATE KEYSPACE demo
  WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};

CREATE TABLE demo.events (
  event_id uuid PRIMARY KEY,
  customer_id uuid,
  event_time timestamp,
  amount decimal,
  status text,
  payload text
);
```

The schema is logically equivalent, not byte-for-byte identical, because Oracle and Cassandra use different type systems.

## Load Testing Notes

For this local demo, treat Oracle accepted-write RPS as the primary load metric. Kafka and Cassandra are downstream and can lag. To inspect the downstream side:

- Kafka UI: check the `events` topic and sink consumer group.
- `make kafka-lag`: inspect consumer lag.
- `make cassandra-count`: compare Cassandra row count against Oracle row count.

100k RPS is not realistic for this full stack on one laptop. To investigate 100k RPS seriously, run Oracle, Kafka, Cassandra, and the load generator on separate machines, use multiple Kafka partitions and Cassandra nodes, and tune the sink connector tasks/batches.

## Oracle CDC Notes

Debezium Oracle uses LogMiner. `scripts/init-oracle.sh` enables ARCHIVELOG when needed, adds supplemental logging, creates the `c##dbz` LogMiner user, and enables supplemental logging on `demo.events`.

If the Oracle volume was created before this change and connector startup fails, reset the demo with `docker compose down -v`, then run `make up && make init` again.

## Reset

```bash
docker compose down -v
```

This removes all database and Kafka data.
