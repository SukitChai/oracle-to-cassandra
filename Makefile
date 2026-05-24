.PHONY: up down logs init init-oracle api load status oracle-count cassandra-count kafka-lag register-source register-sink restart-cassandra compose-config

RPS ?= 1000
DURATION ?= 60s
WORKERS ?= 128
BATCH ?= 64

up:
	docker compose up -d --build oracle cassandra kafka kafka-ui

down:
	docker compose down

logs:
	docker compose logs -f --tail=200

init:
	./scripts/init-cassandra.sh
	docker compose up -d --build oracle connect api
	./scripts/init-oracle.sh
	./scripts/register-oracle-source.sh
	./scripts/register-cassandra-sink.sh

api:
	docker compose up -d --build api

init-oracle:
	./scripts/init-oracle.sh

register-source:
	./scripts/register-oracle-source.sh

register-sink:
	./scripts/register-cassandra-sink.sh

restart-cassandra:
	docker compose up -d --force-recreate cassandra

load:
	cd app && go run ./cmd/loadgen \
		-oracle-dsn oracle://demo:demo@localhost:1521/FREEPDB1 \
		-rps $(RPS) \
		-duration $(DURATION) \
		-workers $(WORKERS) \
		-batch-size $(BATCH)

status:
	docker compose ps
	curl -s http://localhost:8083/connectors | jq .

oracle-count:
	docker compose exec -T oracle sqlplus -s demo/demo@//localhost:1521/FREEPDB1 @/tmp/count.sql

cassandra-count:
	docker compose exec -T cassandra cqlsh -e 'SELECT COUNT(*) FROM demo.events;'

kafka-lag:
	docker compose exec -T kafka /opt/bitnami/kafka/bin/kafka-consumer-groups.sh --bootstrap-server kafka:9092 --describe --all-groups

compose-config:
	docker compose config
