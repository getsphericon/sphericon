# Outbound calls to third-party hooks

Sphericon calls other services' URLs from two places: a Webhook endpoint (domain events to a URL) and an HTTP
step of an Automation or an HTTP Action of a Rule. Both go through the one hardened client
(`webhook.NewClient`); a second caller never builds its own, because the one prior-art project whose campaign
action did (Mautic) skipped the SSRF check. Everything is core and works with no configuration.

## Decisions

- **Internal targets are an Instance setting, never a Workspace's.** Private ranges stay blocked
  unconditionally. A Self-hoster names the hosts and ports that may be reached (an n8n or Node-RED
  container on the same network) in one environment variable, off by default and unset in SaaS. A
  Workspace must not open the Instance's network to itself, so the allowlist has no per-Workspace
  form. It also lets a test run the real client against `httptest`.
- **A Webhook endpoint disables itself, by a rule that survives a restart.** It stores its consecutive failures,
  last error and reason for being disabled. A 410, or persistent failure over a window of time (a count alone
  would let a restart in a burst retire a healthy endpoint), disables it and mails its owners. Threshold, window
  and horizon are constants, not settings.
- **The retry horizon is 72 hours**, not river's default of about four, so that a receiver down for a weekend
  still gets the event. Each retry waits its delay spread by ±10%, drawn uniformly as in river's default policy,
  so deliveries that failed together against one receiver do not all retry at the same instant when it comes
  back. The attempts a call is queued with are counted from the shortest waits, so the last one of an HTTP step
  or a Rule's HTTP Action still falls at or after the horizon. A Webhook delivery is given up 72 hours after it
  was kept, with no request later than that, and one whose endpoint is disabled waits for it to be enabled
  ([[0418-a-webhook-delivery-that-waits-is-kept-until-its-turn]]).
- **A 429 is not a failure and pauses the receiver** until its `Retry-After`: every queued call to it is held
  back, and one receiver takes at most half of a queue's workers
  ([[0416-a-429-pauses-the-receiver-and-one-receiver-never-takes-every-worker]]). A `503` with `Retry-After`
  pauses it too, and is still a failure (ADR 0418).
- **An HTTP step and a Rule's HTTP Action retry only what another attempt can fix**: a timeout, a transport
  error, a 5xx, a 408. A blocked address or any other 4xx fails at once.
- **A call that got no HTTP status fails as a kind**: `timeout`, `blocked_address`, `dns`, `connection_refused`,
  `connection_reset`, `tls`, `protocol` or, for none of those, `network`. The text of the transport error may
  name an address of the Instance's own network, so no answer of the app holds it. The log does not either: a
  receiver that does not answer is its owner's matter, and the kind on the attempt, the Step or the Firing tells
  them what to check.
- **A delivery and its attempts are kept 30 days** and readable through `/api`, a kept delivery can be
  redelivered, and the secret changes by Key rotation, with two live signatures for 24 hours
  ([[0345-a-webhook-endpoint-keeps-its-deliveries-and-redelivers]]). A sample event of a chosen type can be sent
  to check the URL and the signature.
- **Header values and a signing secret are kept for the destination they were entered for.** A save that changes
  the URL's scheme, host or port asks for them again; a changed path or query keeps them.
- **An HTTP step holds its own URL and does not reference a Webhook endpoint.** A Webhook endpoint is a
  subscription with a secret and failure state; an HTTP step is a one-off call for one Contact, so the
  Workspace's copy-at-author-time rule applies (URL, header values and body live in the step; the URL and header
  values are secrets, since a Zapier or Slack hook URL is itself the credential). The body is a Liquid template
  rendered by the email engine's JSON mode (no file tags), checked as JSON when the step is saved. Each value a
  `{{ }}` writes is escaped as the inside of a JSON string, after its filters, so a value cannot change the
  structure; `safe` writes a value raw (a captured block, already escaped). Third-party hooks do not verify
  signatures, so the request is signed only when the author sets a secret. A failed call fails the Enrollment;
  there is no continue-on-error mode. A JSON response is kept on the Enrollment for later Steps as `http.<name>`
  ([[0161-an-http-steps-json-response-is-kept-for-later-steps]]).
- **Out of scope.** Methods other than POST.

## Considered options

- **An HTTP step that picks one of the Workspace's Webhook endpoints.** It would couple a Contact-level call to
  an event subscription's secret, failure state and event filter, none of which apply.
- **A per-Workspace internal allowlist.** Rejected for the reason above.
- **No delivery table and no replay**, the endpoint's state being the record. We did this and dropped it: an
  owner could not see what happened, and an event the receiver lost could not be sent again (ADR 0345).
- **A new secret that stops the old one at once.** We did this and dropped it: a receiver that verifies
  signatures broke until it was redeployed (ADR 0345).
- **A 429 that holds back only the call it answered.** We did this and dropped it: the next delivery was sent at
  once and refused in its turn, and the refused ones held every worker of the queue (ADR 0416).
