# The external contract as ogen builds its server from. The headers below have one writer each,
# the server's middleware (RateLimit, RateLimit-Policy, Sphericon-Version) or the Idempotency-Key
# replay (Idempotent-Replayed), never a handler (ADR 0025, ADR 0222). ogen turns every response
# header into a field of its wrapper type, which a response converter would have to map (ADR 0239
# forbids ignoring one), so the server is generated from the contract without them. The published
# contract, the SDKs and the rateLimitHeaders decorator check keep them. The 412, 428 and 429
# responses are dropped too: the server writes them through its error handler, never as a typed
# handler answer, and each would bring back the per-operation sum type (ADR 0344, ADR 0103).
# The `webhooks` object describes what a receiver is sent, not what the server serves: ogen would
# build a client for it that does not compile with the client editors on.
def serverStatuses: ["412", "428", "429"];
def serverWritten: ["RateLimit", "RateLimit-Policy", "Sphericon-Version", "Idempotent-Replayed"];

del(.webhooks)
| .paths |= with_entries(
  .value |= with_entries(
    if (.value | type) == "object" and (.value.responses | type) == "object"
    then .value.responses |= del(.[serverStatuses[]])
    | .value.responses |= with_entries(
      if (.value | type) == "object" and (.value.headers | type) == "object"
      then .value.headers |= del(.[serverWritten[]])
        | if (.value.headers | length) == 0 then .value |= del(.headers) else . end
      else . end)
    else . end))
# The `webhooks` object describes what a receiver is sent (ADR 0345); the server sends no request through
# a generated client, and ogen's webhook client does not compile, so the server is built without it.
| del(.webhooks)
