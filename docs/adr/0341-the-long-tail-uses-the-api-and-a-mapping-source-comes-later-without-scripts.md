---
status: accepted
build: done
---

# The long tail uses the API, and a mapping source comes later without scripts

Extends [[0336-data-sources-receive-events-independently-of-imports]].

A service without an adapter reaches a Workspace through the HTTP API, called by its own code or
by a workflow service such as Zapier, Make or n8n, with a scoped token. No generic incoming
webhook ships in this release. When demand appears, a source that maps any service's payloads
comes as one more adapter, within these limits, so that it is never built as an open endpoint:

- Its mapping is declarative: no scripts and no network calls.
- A delivery is authenticated by the Key of its input or by an HMAC signature of a vetted
  scheme, always with a timestamp tolerance; a secret URL alone is not enough.
- It produces Track and an Identify claim only. A field that would record consent, a subscription
  or a Suppression is refused: incoming data never grants marketing permission.
- Size and rate limits apply, and the mapping is tested on a sample before it is turned on.

Platforms that offer such an endpoint in the product authenticate it by its URL or a write key,
and some let a mapping write a subscription state; both are what these limits rule out.
