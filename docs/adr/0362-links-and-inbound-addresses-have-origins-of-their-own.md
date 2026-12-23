---
status: accepted
build: done
---

# Links and inbound addresses have origins of their own

What leaves the Instance and cannot be edited afterwards carried `SPHERICON_APP_URL`: the links in mail of a
Workspace with no serving Tracking domain, the pictures it uploaded, and the hook and source addresses given
to providers. So the app could never leave that host, and one sender's links could get the host its Members
sign in on blocked. A registrar or a registry can also suspend a domain, which stops every name under it.

## Decisions

- **`SPHERICON_LINK_URL` is the origin of recipient links and of `/media`; `SPHERICON_INGEST_URL` is the
  origin of `/hooks/` and `/sources/`.** Both are optional and default to `SPHERICON_APP_URL`. The tracker,
  the forms and MCP keep the settings they have.
- **Two settings, not one.** A blocklist of link hosts does not act on a provider's `POST`, but a suspended
  domain takes the callbacks with it. An operator who wants one public host sets both to it.
- **A link or an ingest host apart from the app's serves its own paths, the health probes and nothing
  else**, so nobody signs in on a host that strangers' links made suspicious. A host given to several
  settings serves the paths of each. The app's host goes on serving every path.
- **The bare link host says what it is and where to report abuse** (`SPHERICON_SUPPORT_EMAIL`), as M3AAWG's
  Sender Best Common Practices ask of every domain a message names.
- **A callback is checked against the origin it was posted to**, the ingest one or the app's, because some
  providers sign the whole address. An address given out before the setting keeps working. One given out on
  an origin that is no longer configured keeps working unless its provider signs the address: that provider
  gets the new one.
- **A link's page still opens on `SPHERICON_APP_URL`**: the link redirects to the Preference page and the
  confirmation page, so recipients must reach the app's host.
- **Each origin keeps the rule of [[0036-paths-embedded-in-sent-mail-and-customer-sites-outlive-a-major]]**:
  once used, it goes on serving.

## Considered options

- **One public origin for all of it.** A setting less, but tenants' links and the callbacks then share one
  domain and one suspension.
- **A subdomain of the app's domain for links.** Its own reputation in most lists, none against a
  suspension. The setting allows it.
