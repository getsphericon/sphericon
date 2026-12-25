---
status: accepted
build: done
---

# A Provider's manifest names the request headers and the categories the app takes

Amends [[0254-a-providers-inbound-callbacks-are-parsed-by-its-go-adapter]] and
[[0307-a-providers-setup-is-standard-json-schema-drawn-by-rjsf-and-checked-by-a-validator]] (`x-callback-headers`).

## Context

The app decided by itself which headers of a callback an adapter may read: the ones an SMS account schema listed
in `x-callback-headers`, or, for an email or Telegram Integration, those whose names looked like a signature. A
service that signs under other names (SendGrid, Resend and Telnyx do) had every callback refused as forged. The
app also held the list of a Provider's categories, so a release of `integrations` with a new one needed a release
of the app first.

## Decision

- **The manifest's `request_headers` and `Content-Type` are what every callback forwards**: email, SMS, Telegram
  and Data sources. The app keeps no filter of its own: registration in `integrations` refuses a manifest that
  declares a browser's or a proxy's credentials, for an adapter in the process and for one of a remote executor.
- **A category is the `id` and the English `title` the manifest gives it.** The app holds no list of them, and no
  category decides whether a Provider is shown. A console that knows an id may translate it and shows the title of
  any other.

## Considered options

- **A filter of names in the app beside the manifest's list.** Two places would have to agree on each new
  signature header, and the refusal would be silent.
- **A closed set of categories in the contract.** A new one would break every app built before it.
