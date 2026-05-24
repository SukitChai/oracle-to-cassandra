#!/usr/bin/env bash
set -euo pipefail

deadline=$((SECONDS + 240))

until docker exec -i demo-oracle timeout 20 sqlplus -L -s demo/demo@//localhost:1521/FREEPDB1 <<'SQL' >/dev/null 2>&1
SELECT 1 FROM dual;
EXIT;
SQL
do
  if (( SECONDS > deadline )); then
    echo "Timed out waiting for Oracle SQL. Run: docker compose logs oracle" >&2
    exit 1
  fi
  sleep 5
done

log_mode=$(
  docker exec -i demo-oracle sqlplus -s 'sys/oracle@//localhost:1521/FREE as sysdba' <<'SQL' | tr -d '[:space:]'
SET HEADING OFF
SET FEEDBACK OFF
SELECT log_mode FROM v$database;
EXIT;
SQL
)

if [[ "$log_mode" == "NOARCHIVELOG" ]]; then
  docker exec -i demo-oracle sqlplus -s '/ as sysdba' <<'SQL'
SHUTDOWN IMMEDIATE;
STARTUP MOUNT;
ALTER DATABASE ARCHIVELOG;
ALTER DATABASE OPEN;
ALTER PLUGGABLE DATABASE ALL OPEN;
EXIT;
SQL

  deadline=$((SECONDS + 240))
  until docker exec -i demo-oracle timeout 20 sqlplus -L -s demo/demo@//localhost:1521/FREEPDB1 <<'SQL' >/dev/null 2>&1
SELECT 1 FROM dual;
EXIT;
SQL
  do
    if (( SECONDS > deadline )); then
      echo "Timed out waiting for Oracle after enabling ARCHIVELOG. Run: docker compose logs oracle" >&2
      exit 1
    fi
    sleep 5
  done
fi

docker exec -i demo-oracle sqlplus -s 'sys/oracle@//localhost:1521/FREE as sysdba' <<'SQL'
WHENEVER SQLERROR EXIT SQL.SQLCODE
ALTER DATABASE ADD SUPPLEMENTAL LOG DATA;

DECLARE
  user_count NUMBER;
BEGIN
  SELECT COUNT(*) INTO user_count FROM all_users WHERE username = 'C##DBZ';
  IF user_count = 0 THEN
    EXECUTE IMMEDIATE 'CREATE USER c##dbz IDENTIFIED BY dbz CONTAINER=ALL';
  END IF;
END;
/

GRANT CREATE SESSION TO c##dbz CONTAINER=ALL;
GRANT SET CONTAINER TO c##dbz CONTAINER=ALL;
GRANT SELECT ON V_$DATABASE TO c##dbz CONTAINER=ALL;
GRANT FLASHBACK ANY TABLE TO c##dbz CONTAINER=ALL;
GRANT SELECT ANY TABLE TO c##dbz CONTAINER=ALL;
GRANT SELECT_CATALOG_ROLE TO c##dbz CONTAINER=ALL;
GRANT EXECUTE_CATALOG_ROLE TO c##dbz CONTAINER=ALL;
GRANT SELECT ANY TRANSACTION TO c##dbz CONTAINER=ALL;
GRANT LOGMINING TO c##dbz CONTAINER=ALL;
GRANT CREATE TABLE TO c##dbz CONTAINER=ALL;
GRANT LOCK ANY TABLE TO c##dbz CONTAINER=ALL;
GRANT CREATE SEQUENCE TO c##dbz CONTAINER=ALL;
GRANT EXECUTE ON DBMS_LOGMNR TO c##dbz CONTAINER=ALL;
GRANT EXECUTE ON DBMS_LOGMNR_D TO c##dbz CONTAINER=ALL;
GRANT SELECT ON V_$LOG TO c##dbz CONTAINER=ALL;
GRANT SELECT ON V_$LOG_HISTORY TO c##dbz CONTAINER=ALL;
GRANT SELECT ON V_$LOGMNR_LOGS TO c##dbz CONTAINER=ALL;
GRANT SELECT ON V_$LOGMNR_CONTENTS TO c##dbz CONTAINER=ALL;
GRANT SELECT ON V_$LOGMNR_PARAMETERS TO c##dbz CONTAINER=ALL;
GRANT SELECT ON V_$LOGFILE TO c##dbz CONTAINER=ALL;
GRANT SELECT ON V_$ARCHIVED_LOG TO c##dbz CONTAINER=ALL;
GRANT SELECT ON V_$ARCHIVE_DEST_STATUS TO c##dbz CONTAINER=ALL;
ALTER USER c##dbz QUOTA UNLIMITED ON USERS CONTAINER=ALL;
EXIT;
SQL

docker exec demo-oracle sqlplus -s demo/demo@//localhost:1521/FREEPDB1 @/container-entrypoint-initdb.d/init.sql

docker exec -i demo-oracle sqlplus -s demo/demo@//localhost:1521/FREEPDB1 <<'SQL'
ALTER TABLE events ADD SUPPLEMENTAL LOG DATA (ALL) COLUMNS;
EXIT;
SQL
