#!/bin/sh
set -eu

# The viewer of the Sentry local server takes the server's stream URL, encoded, as its `url`.
spotlight_viewer="https://local.sentry.dev/?url=$(printf %s "$SENTRY_SPOTLIGHT" | sed 's#:#%3A#g; s#/#%2F#g')"

port=""
if [ "$CADDY_PORT" != 443 ]; then
  port=":$CADDY_PORT"
fi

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
  Mailpit · captured email    https://$SPHERICON_MAIL_HOST$port
  Brightpath · demo site      https://$SPHERICON_DEMO_HOST$port
  Sentry · browser errors     $spotlight_viewer$grafana

Connect from your code
  External API base URL       $SPHERICON_DEMO_API_URL
  Tracking collector          $SPHERICON_DEMO_COLLECT_URL

Running services
  Caddy (HTTPS :$CADDY_PORT), Go backend (:$BACKEND_PORT), Vite frontend (:$FRONTEND_PORT)
  Brightpath (:$DEMO_PORT), Mailpit (SMTP :$SPHERICON_MAILPIT_SMTP_PORT), CoreDNS (:$DNS_PORT)
  Sentry local server (:$SPOTLIGHT_PORT)
  PostgreSQL at $PGHOST:$PGPORT, database $PGDATABASE

  Stack logs     mise daemons logs --group stack
  Backend logs   mise daemons logs backend
  Stop stack     mise run dev:down

Start fresh with fixtures (deletes all data in $PGDATABASE)
  mise run dev:reset
EOF
