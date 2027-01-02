-- An Order for each order.completed Event with its Movements, and 5M Outbound messages.
SET session_replication_role = replica;
SET synchronous_commit = off;
INSERT INTO orders (id, created_at, updated_at, order_id, currency, lines, contact_id, broadcast_id, credited_channel, credited_message_id, credited_click_at, workspace_id)
SELECT e.id, e.created_at, e.created_at, e.properties ->> 'orderId', e.properties ->> 'currency',
  (SELECT jsonb_agg(jsonb_build_object('sku', 'SKU-' || floor(5000 * gen.u(e.id * 8 + l, 40))::int, 'name', 'Item ' || l, 'brand', gen.pick('{Acme,Umbrella,Initech,Hooli}', gen.u(e.id * 8 + l, 41)),
     'category', gen.pick('{Hats,Shoes,Bags,Shirts,Coats}', gen.u(e.id * 8 + l, 42)), 'quantity', 1 + floor(3 * gen.u(e.id * 8 + l, 43))::int, 'price', round((5 + 200 * gen.u(e.id * 8 + l, 44))::numeric, 2)))
   FROM generate_series(1, 1 + floor(3 * gen.u(e.id, 45))::int) l),
  e.contact_id,
  CASE WHEN gen.u(e.id, 46) < 0.25 THEN 1 + ((e.id + 3) / 4) / 12500 END,
  CASE WHEN gen.u(e.id, 46) < 0.25 THEN CASE WHEN gen.u(e.id, 47) < 0.9 THEN 'email' ELSE 'sms' END END,
  CASE WHEN gen.u(e.id, 46) < 0.25 THEN (e.id + 3) / 4 END,
  CASE WHEN gen.u(e.id, 46) < 0.25 THEN e.occurred_at - interval '2 hours' END, 1
FROM events e WHERE e.workspace_id = 1 AND e.action = 'order.completed' ORDER BY e.id;

INSERT INTO order_movements (created_at, updated_at, kind, currency, occurred_at, order_id, workspace_id, change)
SELECT at, at, kind, currency, at, order_id, 1, change FROM (
  SELECT e.id AS order_id, e.properties ->> 'currency' AS currency, m.kind, e.occurred_at + m.after AS at, m.change
  FROM events e, LATERAL (SELECT (e.properties ->> 'total')::numeric AS total) t, LATERAL (VALUES
    ('completed', interval '0', t.total, true),
    ('refunded', interval '5 days', -round(t.total * 0.4, 2), gen.u(e.id, 48) < 0.08),
    ('cancelled', interval '1 day', -t.total, gen.u(e.id, 48) > 0.97)) m(kind, after, change, holds)
  WHERE e.workspace_id = 1 AND e.action = 'order.completed' AND m.holds) x ORDER BY at;

INSERT INTO outbound_messages (id, created_at, updated_at, kind, idempotency_key, channel, destination, contact_id, sending_source, sending_domain, provider_message_id, delivery_state,
  claimed_at, handed_over_at, sent_at, delivered_at, bounced_at, hard_bounced_at, complained_at, opened_at, clicked_at, tracked, tracking_decided_at, tracking_withdrawn_at, broadcast_id, subject, workspace_id)
SELECT g, at, at, kind, 'k-' || g, channel, CASE channel WHEN 'email' THEN 'person' || c || '@example.com' ELSE '+1' || (2000000000 + c) END, c,
  CASE kind WHEN 'broadcast' THEN 'broadcasts' END, CASE channel WHEN 'email' THEN 'mail.example.com' END, md5('p' || g), state, at, at,
  CASE WHEN state IN ('sent', 'unconfirmed') THEN at END,
  CASE WHEN state = 'sent' AND r > 0.03 THEN at + interval '20 seconds' END,
  CASE WHEN state = 'sent' AND r <= 0.02 THEN at + interval '30 seconds' END, CASE WHEN state = 'sent' AND r <= 0.008 THEN at + interval '30 seconds' END,
  CASE WHEN state = 'sent' AND r > 0.9993 THEN at + interval '1 day' END,
  CASE WHEN state = 'sent' AND channel = 'email' AND tracked AND gen.u(g, 64) < 0.28 THEN at + make_interval(secs => 86400 * gen.u(g, 65)) END,
  CASE WHEN state = 'sent' AND tracked AND gen.u(g, 66) < 0.05 THEN at + make_interval(secs => 90000 * gen.u(g, 67)) END,
  tracked, at, CASE WHEN tracked AND gen.u(g, 68) < 0.01 THEN at + interval '40 days' END,
  CASE WHEN kind = 'broadcast' THEN 1 + g / 12500 END, CASE channel WHEN 'email' THEN 'News of week ' || g / 50000 END, 1
FROM generate_series(1, 5000000) g,
  LATERAL (SELECT gen.at(g, 5000000) AS at, gen.u(g, 60) AS r, gen.contact_of(gen.u(g, 61)) AS c,
    CASE WHEN gen.u(g, 62) < 0.9 THEN 'email' ELSE 'sms' END AS channel,
    CASE WHEN gen.u(g, 63) < 0.75 THEN 'broadcast' WHEN gen.u(g, 63) < 0.93 THEN 'automation' WHEN gen.u(g, 63) < 0.98 THEN 'transactional' ELSE 'confirmation' END AS kind,
    CASE WHEN gen.u(g, 69) < 0.97 THEN 'sent' WHEN gen.u(g, 69) < 0.99 THEN 'skipped' WHEN gen.u(g, 69) < 0.995 THEN 'failed' ELSE 'unconfirmed' END AS state,
    gen.u(g, 70) < 0.93 AS tracked) t;
