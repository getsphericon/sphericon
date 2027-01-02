#!/usr/bin/env bash
# Fills the migrated database of SPHERICON_DATABASE_URL: the indexes of the large tables are dropped, the
# rows written in many transactions (so written_xid varies as it does in the app) and the indexes made
# again from their own definitions.
set -euo pipefail
cd "$(dirname "$0")"
db=$SPHERICON_DATABASE_URL
n=${EVENTS:-20000000} batch=${BATCH:-100000} jobs=${JOBS:-6}
q() { psql -X -q -v ON_ERROR_STOP=1 "$db" "$@"; }
q -f sql/01_base.sql
tables="'events','orders','order_movements','outbound_messages'"
defs=$(mktemp)
q -At -c "SELECT indexdef || ';' FROM pg_indexes WHERE schemaname = 'public' AND tablename IN ($tables) AND indexname NOT LIKE '%_workspace_id_id' AND indexname NOT IN (SELECT conname FROM pg_constraint)" >"$defs"
q -At -c "SELECT format('DROP INDEX %I;', indexname) FROM pg_indexes WHERE schemaname = 'public' AND tablename IN ($tables) AND indexname NOT LIKE '%_workspace_id_id' AND indexname NOT IN (SELECT conname FROM pg_constraint)" | q
echo "indexes dropped: $(wc -l <"$defs")"
seq -f %.0f 1 "$batch" "$n" | xargs -P "$jobs" -I{} bash -c 'psql -X -q -v ON_ERROR_STOP=1 -v from={} -v to=$(({} + '"$batch"' - 1)) -v n='"$n"' "$0" -f sql/02_events.sql' "$db"
echo "events written"
q -c "VACUUM ANALYZE events"
q -f sql/03_orders_messages.sql
echo "orders and messages written"
i=0
while read -r def; do
  q -c "SET maintenance_work_mem = '1GB'" -c "$def" &
  i=$((i + 1))
  if ((i % 3 == 0)); then wait; fi
done <"$defs"
wait
q -c "SELECT setval(pg_get_serial_sequence(t, 'id'), (SELECT 100000000)) FROM unnest(ARRAY['events','orders','order_movements','outbound_messages','contacts','workspaces']) t" >/dev/null
q -c "VACUUM ANALYZE"
q -c "SELECT relname, n_live_tup, pg_size_pretty(pg_relation_size(relid)) AS heap, pg_size_pretty(pg_indexes_size(relid)) AS indexes FROM pg_stat_user_tables ORDER BY pg_total_relation_size(relid) DESC LIMIT 6"
