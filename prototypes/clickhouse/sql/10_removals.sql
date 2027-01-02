-- What a removal costs on a table sorted by (workspace_id, action, occurred_at, id), which has neither the
-- id nor the Contact in front (#4609). Run with: clickhouse client --time --echo -n < 10_removals.sql
-- It changes its own copy of the table.
DROP TABLE IF EXISTS removal_copy SYNC;
CREATE TABLE removal_copy AS events_action_time;
INSERT INTO removal_copy SELECT * FROM events_action_time;
SELECT 'parts and rows', count(), sum(rows), formatReadableSize(sum(bytes_on_disk)) FROM system.parts WHERE active AND table = 'removal_copy';
-- One Event, a thousand Events, one Contact.
DELETE FROM removal_copy WHERE workspace_id = 1 AND id = 123456;
DELETE FROM removal_copy WHERE workspace_id = 1 AND id IN (SELECT number * 9973 + 1 FROM numbers(1000));
-- (A mutation does not see a temporary table: it fails, stays and is tried again until it is killed.)
-- A Contact that got an Event from an Identify: the version before belongs to nobody, and comes back when
-- only the Contact's own version goes.
DROP TABLE IF EXISTS linked SYNC; CREATE TABLE linked ENGINE = MergeTree ORDER BY id AS SELECT id, argMax(contact_id, written_xid) AS contact FROM removal_copy WHERE workspace_id = 1 GROUP BY id HAVING count() > 1 AND argMin(contact_id, written_xid) = 0 ORDER BY id LIMIT 1;
SELECT 'before', id, contact_id, written_xid FROM removal_copy WHERE id IN (SELECT id FROM linked) ORDER BY written_xid;
DELETE FROM removal_copy WHERE workspace_id = 1 AND contact_id = (SELECT contact FROM linked);
SELECT 'after a delete by the Contact', id, contact_id, written_xid FROM removal_copy FINAL WHERE id IN (SELECT id FROM linked);
-- By the ids of every Event any version of which is the Contact's.
DROP TABLE IF EXISTS linked2 SYNC; CREATE TABLE linked2 ENGINE = MergeTree ORDER BY id AS SELECT id, argMax(contact_id, written_xid) AS contact FROM removal_copy WHERE workspace_id = 1 GROUP BY id HAVING count() > 1 AND argMin(contact_id, written_xid) = 0 ORDER BY id DESC LIMIT 1;
DELETE FROM removal_copy WHERE workspace_id = 1 AND id IN (SELECT id FROM removal_copy WHERE workspace_id = 1 AND contact_id = (SELECT contact FROM linked2));
SELECT 'after a delete by the ids', count() FROM removal_copy FINAL WHERE id IN (SELECT id FROM linked2);
-- What is left on the disk.
SELECT 'masked parts', countIf(has_lightweight_delete), count() FROM system.parts WHERE active AND table = 'removal_copy';
SELECT 'count with masks', uniqExact(contact_id) FROM removal_copy FINAL WHERE workspace_id = 1 AND action = 'page_view' AND contact_id != 0;
ALTER TABLE removal_copy APPLY DELETED MASK SETTINGS mutations_sync = 2;
SELECT 'masked parts', countIf(has_lightweight_delete), count() FROM system.parts WHERE active AND table = 'removal_copy';
-- The other way: the ids kept aside, left out at the read.
DROP TABLE IF EXISTS removed SYNC;
CREATE TABLE removed (workspace_id Int64, id Int64) ENGINE = MergeTree ORDER BY (workspace_id, id);
INSERT INTO removed SELECT 1, number * 199 + 1 FROM numbers(100000);
SELECT 'without', uniqExact(contact_id) FROM events_action_time FINAL WHERE workspace_id = 1 AND action = 'page_view' AND contact_id != 0;
SELECT 'left out at the read', uniqExact(contact_id) FROM events_action_time FINAL WHERE workspace_id = 1 AND action = 'page_view' AND contact_id != 0 AND id NOT IN (SELECT id FROM removed WHERE workspace_id = 1);
DROP TABLE removal_copy SYNC;
DROP TABLE removed SYNC; DROP TABLE linked SYNC; DROP TABLE linked2 SYNC;
