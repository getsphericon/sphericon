---
status: superseded by ADR 0293 (a provider the app does not ship implements the adapter interface or serves the gRPC contract)
build: [2892, 2893, 2894, 2895, 2897]
---

# An SMS provider the app does not ship is reached over HTTP

> Amends [[0074-one-integration-per-channel-and-integration-bound-destinations]] (a Self-hoster
> cannot add a provider to send through) and [[0254-a-providers-inbound-callbacks-are-parsed-by-its-go-adapter]]
> (`generic` reads Delivery notices only).

## Context

Every provider in the core is one concrete service with its own Go code. A provider of the app's own choosing is
not the one every Workspace has an account with: SMS is bought from local aggregators, and some of them speak
only SMPP. Email has an open door already, SMTP. SMS has none.

The way back exists: `generic` takes Delivery notices in the app's own shape from a small service the operator
writes. There is no live standard for the way out.

## Decisions

- **A kind of SMS Integration, "SMS over HTTP"**, beside Twilio. It is set up in full on the Integration, as an
  SES-compatible service is: an `https` endpoint, an account id, a secret key and a sender. The secret is
  encrypted and never read back. The service behind the endpoint translates to the provider and needs no store of
  its own.
- **It is the extension point, not a provider.** The core's own providers stay concrete Go adapters, and none of
  them becomes configurable to resemble another service.
- **One `POST` per message**, with HTTP Basic authentication of the account id and the secret key. Its JSON body
  names the app's id of the message, the sender, the number in E.164, the text, the URL for reports and the latest
  time the message may be delivered.
- **The answer is the provider's id of the message, or a refusal** whose reason is one of the closed set of
  [[0079-one-outbound-send-for-every-channel]], with the provider's own code and words. A reason outside the set is
  `ambiguous`.
- **No answer is Unconfirmed, never sent again**
  ([[0245-a-send-goes-out-at-most-once-and-an-unanswered-one-is-unconfirmed]]). Only a refusal as `rate` or
  `transient` is retried.
- **Reports return through `generic`**, which also takes Inbound messages: the number, the text and the
  provider's id. What a STOP means is read by the core, as for every provider.
- **`generic` declares whether Inbound messages come.** Where they do not, a person cannot answer STOP: a
  marketing SMS without `{{ unsubscribe_url }}` is refused at Send, Schedule and Publish, and the console offers no
  opt-in by message on that Integration. Transactional SMS is not concerned.
- **A report of a message this Integration did not send is dropped**: some providers post an account's reports to
  one address.
- **The Sending window is kept up to the hand-over.** The latest time of delivery is for the service to pass on.
- **The call goes through the guarded HTTP client**, as a Webhook does. A private host is allowed by
  `SPHERICON_OUTBOUND_ALLOW`.
- **SMS only.** Another Channel would add a body of its own; nothing is built for it ahead.

## Considered options

- **Imitating Twilio's API.** Its form encoding, its signature over the URL and its error codes would be a
  contract we do not own, imitated in part by everyone.
- **SMPP in the core.** It is a session to keep open, not a request per message.
- **Plugins in the process.** A Go build per install breaks the one image, and a module shares the process's
  memory and secrets.
- **The endpoint as an Instance setting.** An Integration is set up where every other one is.

## Consequences

- The request and the answer are a public contract, versioned with `/api`.
- The operator runs a second hop the app sees only through its answers and reports.
