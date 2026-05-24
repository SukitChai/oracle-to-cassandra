FROM quay.io/debezium/connect:3.4

USER root

RUN microdnf install -y unzip curl && microdnf clean all

RUN mkdir -p /kafka/connect/oracle-jdbc /kafka/connect/cassandra-sink \
  && curl -fsSL -o /kafka/connect/oracle-jdbc/ojdbc11.jar \
    https://repo1.maven.org/maven2/com/oracle/database/jdbc/ojdbc11/23.6.0.24.10/ojdbc11-23.6.0.24.10.jar \
  && curl -fsSL -o /tmp/kafka-connect-cassandra-sink.tar.gz \
    https://downloads.datastax.com/kafka/kafka-connect-cassandra-sink.tar.gz \
  && tar -xzf /tmp/kafka-connect-cassandra-sink.tar.gz -C /kafka/connect/cassandra-sink --strip-components=1 \
  && rm -f /tmp/kafka-connect-cassandra-sink.tar.gz

USER kafka
