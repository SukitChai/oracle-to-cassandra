FROM eclipse-temurin:17-jre

ARG DEBEZIUM_CASSANDRA_VERSION=3.4.0.Final

RUN apt-get update \
  && apt-get install -y --no-install-recommends curl ca-certificates \
  && rm -rf /var/lib/apt/lists/*

RUN mkdir -p /opt/debezium /debezium/config /debezium/data \
  && curl -fsSL -o /opt/debezium/debezium-connector-cassandra.jar \
    https://repo.maven.apache.org/maven2/io/debezium/debezium-connector-cassandra-4/${DEBEZIUM_CASSANDRA_VERSION}/debezium-connector-cassandra-4-${DEBEZIUM_CASSANDRA_VERSION}-jar-with-dependencies.jar

WORKDIR /opt/debezium

CMD ["sh", "-c", "java $JAVA_OPTS -cp '/opt/debezium/*' io.debezium.connector.cassandra.CassandraConnectorTask /debezium/config/cassandra.properties"]
