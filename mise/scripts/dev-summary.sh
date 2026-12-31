#!/bin/sh
set -eu

# Only when the backend exports to the containers of `mise run dev:telemetry`.
grafana=""
if [ -n "${SPHERICON_DEV_TELEMETRY:-}" ]; then
  grafana="
  Grafana · metrics, traces   http://localhost:3000 (mise run dev:telemetry)"
fi

cat <<EOF

Open in your browser
  Sphericon workspace         $SPHERICON_APP_URL
  Staff sign-in               $SPHERICON_APP_URL/console/sign-in
  Mailpit · captured email    https://$SPHERICON_MAIL_HOST$SPHERICON_ORIGIN_PORT
  Brightpath · demo site      https://$SPHERICON_DEMO_HOST$SPHERICON_ORIGIN_PORT$grafana

Connect from your code
  External API base URL       $SPHERICON_DEMO_API_URL
  Tracking collector          $SPHERICON_DEMO_COLLECT_URL

Running services
  Caddy (HTTPS :$CADDY_PORT), Go backend (:$BACKEND_PORT), Vite frontend (:$FRONTEND_PORT)
  Brightpath (:$DEMO_PORT), Mailpit (SMTP :$SPHERICON_MAILPIT_SMTP_PORT), CoreDNS (:$DNS_PORT)
  PostgreSQL at $PGHOST:$PGPORT, database $PGDATABASE

  Stack logs     mise daemons logs --group stack
  Backend logs   mise daemons logs backend
  Stop stack     mise run dev:down

Start fresh with fixtures (deletes all data in $PGDATABASE)
  mise run dev:reset
EOF
