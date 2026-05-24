#!/usr/bin/env bash
set -euo pipefail

# Cassandra 4.x rejects the old 3.x CDC setting. Remove it in case an older
# version of this script appended it to an existing container filesystem.
sed -ri '/^cdc_free_space_in_mb:/d' /etc/cassandra/cassandra.yaml
sed -ri 's/^(cdc_enabled:).*/\1 true/' /etc/cassandra/cassandra.yaml

sed -ri '/^cdc_total_space:/d' /etc/cassandra/cassandra.yaml
printf '\ncdc_total_space: 4096MiB\n' >> /etc/cassandra/cassandra.yaml

exec /usr/local/bin/docker-entrypoint.sh "$@"
