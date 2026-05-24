CREATE KEYSPACE IF NOT EXISTS demo
  WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};

CREATE TABLE IF NOT EXISTS demo.events (
  event_id uuid PRIMARY KEY,
  customer_id uuid,
  event_time timestamp,
  amount decimal,
  status text,
  payload text
);
