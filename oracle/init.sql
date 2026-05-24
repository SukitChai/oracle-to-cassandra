BEGIN
  EXECUTE IMMEDIATE '
    CREATE TABLE events (
      event_id VARCHAR2(36) PRIMARY KEY,
      customer_id VARCHAR2(36),
      event_time TIMESTAMP,
      amount NUMBER(18, 2),
      status VARCHAR2(32),
      payload CLOB
    )';
EXCEPTION
  WHEN OTHERS THEN
    IF SQLCODE != -955 THEN
      RAISE;
    END IF;
END;
/

BEGIN
  EXECUTE IMMEDIATE 'CREATE INDEX events_event_time_idx ON events(event_time)';
EXCEPTION
  WHEN OTHERS THEN
    IF SQLCODE != -955 THEN
      RAISE;
    END IF;
END;
/
