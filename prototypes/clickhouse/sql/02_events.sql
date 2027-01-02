-- Events :from to :to of :n. One action each, by its share of a shop's history.
SET session_replication_role = replica;
SET synchronous_commit = off;
INSERT INTO events (id, created_at, updated_at, source_id, contact_id, visitor_id, action, properties, occurred_at, machine, broadcast_id, url, workspace_id)
SELECT g, at + interval '2 seconds', at + interval '2 seconds',
  CASE WHEN a.action LIKE 'email.%' OR a.action LIKE 'message.%' THEN 'provider:ses:' || md5(g::text)
       WHEN a.action = 'order.completed' THEN 'source:order:' || g ELSE 'client:' || md5(g::text) END,
  CASE WHEN a.action IN ('page_view', 'session_started') AND gen.u(g, 11) < 0.2 THEN NULL ELSE gen.contact_of(gen.u(g, 12)) END,
  CASE WHEN a.action IN ('page_view', 'session_started') THEN 'v-' || substr(md5((g / 7)::text), 1, 20) END,
  a.action,
  CASE
    WHEN a.action = 'page_view' THEN jsonb_build_object(
      'url', 'https://shop.example.com/' || gen.pick('{pricing,blog,products,products,products,about,help,cart}', gen.u(g, 13)) || '/' || floor(2000 * gen.u(g, 14))::int,
      'title', 'Page ' || floor(2000 * gen.u(g, 14))::int || ' of the shop', 'referrer', gen.pick('{https://www.google.com/,https://www.facebook.com/,"",https://news.example.com/}', gen.u(g, 15)),
      'device', gen.pick('{desktop,mobile,tablet}', gen.u(g, 16)), 'duration', round((300 * gen.u(g, 17))::numeric, 1))
    WHEN a.action = 'session_started' THEN jsonb_build_object('device', gen.pick('{desktop,mobile,tablet}', gen.u(g, 16)), 'utm_source', gen.pick('{google,newsletter,facebook,bing}', gen.u(g, 18)))
    WHEN a.action = 'product_viewed' THEN jsonb_build_object('sku', 'SKU-' || floor(5000 * gen.u(g, 19))::int,
      'category', gen.pick('{Hats,Shoes,Bags,Shirts,Coats}', gen.u(g, 20)), 'price', round((5 + 495 * power(gen.u(g, 21), 2))::numeric, 2), 'currency', 'USD', 'in_stock', gen.u(g, 22) < 0.9)
    WHEN a.action = 'added_to_cart' THEN jsonb_build_object('sku', 'SKU-' || floor(5000 * gen.u(g, 19))::int,
      'price', round((5 + 495 * power(gen.u(g, 21), 2))::numeric, 2), 'quantity', 1 + floor(4 * gen.u(g, 23))::int,
      'labels', jsonb_build_array(gen.pick('{sale,new,gift}', gen.u(g, 24)), gen.pick('{vip,clearance,bundle}', gen.u(g, 25))))
    WHEN a.action = 'survey_answered' THEN jsonb_build_object('score', floor(11 * gen.u(g, 26))::int, 'comment', gen.pick('{great,Great service,too slow,okay,would buy again}', gen.u(g, 27)), 'vip', gen.u(g, 28) < 0.1)
    WHEN a.action = 'message.delivered' THEN jsonb_build_object('channel', 'email', 'outboundMessageId', m.id, 'broadcastId', m.b, 'sendingDomain', 'mail.example.com', 'surface', 'broadcast')
    WHEN a.action = 'email.opened' THEN jsonb_build_object('outboundMessageId', m.id, 'broadcastId', m.b, 'sendingDomain', 'mail.example.com', 'machine', gen.u(g, 29) < 0.3)
    WHEN a.action = 'message.clicked' THEN jsonb_build_object('channel', CASE WHEN gen.u(g, 30) < 0.9 THEN 'email' ELSE 'sms' END, 'outboundMessageId', m.id, 'broadcastId', m.b,
      'machine', false, 'url', 'https://shop.example.com/' || gen.pick('{pricing,sale,products,blog}', gen.u(g, 13)), 'surface', 'broadcast')
    WHEN a.action = 'order.completed' THEN jsonb_build_object('orderId', 'O-' || g, 'total', round((10 + 490 * power(gen.u(g, 31), 2))::numeric, 2),
      'currency', CASE WHEN gen.u(g, 32) < 0.9 THEN 'USD' ELSE gen.pick('{EUR,CAD}', gen.u(g, 33)) END, 'status', 'paid')
    ELSE jsonb_build_object('plan', gen.pick('{starter,pro,enterprise}', gen.u(g, 34)))
  END,
  at,
  a.action = 'email.opened' AND gen.u(g, 29) < 0.3,
  CASE WHEN a.action LIKE 'email.%' OR a.action LIKE 'message.%' THEN m.b END,
  CASE WHEN a.action = 'page_view' THEN 'https://shop.example.com/' || gen.pick('{pricing,blog,products,products,products,about,help,cart}', gen.u(g, 13)) END,
  1
FROM generate_series(:from::bigint, :to::bigint) g,
  LATERAL (SELECT gen.at(g, :n) AS at, gen.u(g, 10) AS r) t,
  LATERAL (SELECT (g + 3) / 4 AS id, 1 + ((g + 3) / 4) / 12500 AS b) m,
  LATERAL (SELECT CASE
     WHEN g % 60000 = 7 THEN 'webinar_attended'
     WHEN g % 1000 = 9 THEN 'plan_upgraded'
     WHEN r < 0.48 THEN 'page_view' WHEN r < 0.53 THEN 'session_started' WHEN r < 0.65 THEN 'product_viewed'
     WHEN r < 0.69 THEN 'added_to_cart' WHEN r < 0.70 THEN 'survey_answered' WHEN r < 0.84 THEN 'message.delivered'
     WHEN r < 0.93 THEN 'email.opened' WHEN r < 0.96 THEN 'message.clicked' ELSE 'order.completed' END AS action) a;
