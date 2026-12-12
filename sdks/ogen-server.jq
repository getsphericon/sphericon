# The external contract as ogen builds its server from. The headers below have one writer each,
# the server's middleware (RateLimit, RateLimit-Policy, Sphericon-Version) or the Idempotency-Key
# replay (Idempotent-Replayed), never a handler (ADR 0025, ADR 0222). ogen turns every response
# header into a field of its wrapper type, which a response converter would have to map (ADR 0239
# forbids ignoring one), so the server is generated from the contract without them. The published
# contract, the SDKs and the rateLimitHeaders decorator check keep them.
def serverWritten: ["RateLimit", "RateLimit-Policy", "Sphericon-Version", "Idempotent-Replayed"];

.paths |= with_entries(
  .value |= with_entries(
    if (.value | type) == "object" and (.value.responses | type) == "object"
    then .value.responses |= with_entries(
      if (.value | type) == "object" and (.value.headers | type) == "object"
      then .value.headers |= del(.[serverWritten[]])
        | if (.value.headers | length) == 0 then .value |= del(.headers) else . end
      else . end)
    else . end))
