---
status: accepted
build: done
---

# A Webhook endpoint leaves out the changes of the API tokens it names

> Amends [[0345-a-webhook-endpoint-keeps-its-deliveries-and-redelivers]] (which endpoints a delivery is kept for).

> **Amended by [[0421-a-webhook-delivery-says-what-made-the-change]]:** the payload carries the source, and a
> Personal token, an Agent connection and an Organization token mark the kind of credential, with no id. What an
> endpoint leaves out is unchanged.

## Context

An endpoint chooses event types and Channels, and never where a change came from. A server that records 30,000
opt-outs through `/api` gets 30,000 `email.unsubscribed` deliveries about what it already knows. They delay the few it
needs, those of the people who unsubscribed themselves, and a server that answers a webhook with another API call can
loop. A receiver can drop an opt-out by its `via: api`, but only after it was sent, and most other events do not say
where they came from.

What others do, read on 2026-12-29 ("not stated" means that the pages read do not say it):

| Who                                                                              | Choice by source                              | Default                                | In the payload                                            |
| -------------------------------------------------------------------------------- | --------------------------------------------- | -------------------------------------- | --------------------------------------------------------- |
| [Mailchimp](https://mailchimp.com/developer/marketing/api/list-webhooks/)        | `sources`: `user`, `admin`, `api`             | Not stated                             | Not stated                                                |
| [ActiveCampaign](https://developers.activecampaign.com/reference/create-webhook) | `sources`: `public`, `admin`, `api`, `system` | None: the field is required            | `initiated_from`, `initiated_by`                          |
| [Pipedrive](https://pipedrive.readme.io/docs/guide-for-webhooks-v2)              | Not stated                                    | Not stated                             | `change_source`: `app` or `api`                           |
| [Brevo](https://developers.brevo.com/docs/marketing-webhooks)                    | Not stated                                    | Not stated                             | `api_key_name`, on some events: which key made the change |
| [Stripe](https://docs.stripe.com/api/events/object)                              | Not stated                                    | Events caused by API requests are sent | `request.id`                                              |
| Mautic, Notifuse, Chatwoot (source code)                                         | None found                                    | Sent                                   | No source found                                           |

None of them is seen to leave out the changes of an API by default, and none offers a choice by the credential. GitLab
and Gitea solve only the loop: GitLab detects a recursion of webhooks, and Gitea starts no workflow for most events
that its own Actions user caused.

## Decisions

- **A new endpoint gets the events of every API token.** "Through the API" is not "by this receiver": when a CRM
  records an opt-out through `/api`, the customer's site has to hear of it.
- **The owner leaves out the changes of the API tokens they name** (`excludedApiTokenIds`, empty by default, on `/api`
  and in the console). That is what "my own requests" means. It holds for every event type the endpoint selects, those
  that need an explicit subscription included.
- **The choice is made where the delivery would be kept.** No row is written for a change left out, so it is in no
  count of what waits, in no attempt and in no Redelivery. The other endpoints keep theirs. The list decides from then
  on: a delivery kept before still goes out, and can be redelivered.
- **A change made with a token is what its request publishes in its own transaction**, what a subscriber publishes
  there included. The authentication of the token marks the context of the request, and the bus stamps the mark on the
  envelope (`changeSource`), as it does the one of a send lock ([[0365-a-person-approves-what-an-agent-sends]]). The
  mark is not written to the metadata of a job, unlike the chain, so what a job publishes later is no change of the
  token. What a Rule or an Automation does in answer is therefore delivered: the server that made the change does not
  know of it. The one exception is an Enrollment that an opt-out ends at once, in the transaction that records it
  (an exit that covers the Automation's own email): a subscriber publishes its end, so it is part of the change and is left
  out with it.
- **Only an API token can be named**, one of the endpoint's Workspace that is not revoked. A Personal token, an Agent
  connection and an Organization token leave no mark. Naming one of them, or a token of another Workspace, is refused
  on the field with the same words as a token that does not exist. An expired token can be named: it is not revoked,
  and makes no changes.
- **The choice stays on the token it named.** A revoked token stays in the list, shown as revoked, until the owner
  takes it out, and cannot be put back. The token that replaces it is heard until the owner names it.
- **The list is rows of its own** (`webhook_endpoint_excluded_tokens`), each with a key to the endpoint and to the
  token in the same Workspace, and goes with either of them. A change of it is a change of the endpoint: it moves the
  revision ([[0119-an-edit-names-the-revision-it-was-made-on]]) and is in the endpoint's Audit entry.
- **The console says what is lost**: another system that listens on the same endpoint does not learn of these changes
  either. Two systems that both write and both listen each need an endpoint of their own.

## Considered options

- **Leave out API changes by default.** The customer's other systems would never learn of them, and nothing would tell
  the owner.
- **Leave out the whole API**, as Mailchimp's `sources` does. It loses the changes of every other system that writes
  over `/api`, which are the ones this receiver does not know of.
- **Carry the choice over to the token that replaces a revoked one.** Nothing says which token replaces which, and
  events would be dropped with nobody told.
- **Let an Agent connection be named.** It acts for a User, and what it changes is seldom known to the receiver of a
  webhook. Nothing here prevents it later.
- **Tell a request's own events by their empty `causationId`.** A subscriber that runs inside the transaction of the
  request publishes with a cause, and its events are part of the change.
- **Let the receiver filter by `via`.** Only opt-outs have it, it names no token, and the delivery was sent by then.
- **A list of ids in a column of the endpoint.** Nothing would keep an id in the Workspace or take it out with its
  token.

## Consequences

- **A change that a request hands to a background job is delivered**, such as a bulk Erasure, even to an endpoint that
  names the token.
- The mark says who made the change and never what the event means. No consumer but the Webhook endpoints' reads it,
  and the payload does not carry it.
- The migration only adds a table. The previous release runs on the new schema and ignores it: while it runs, an
  endpoint gets every change ([[0368-a-removal-takes-two-releases]]). An event queued before the upgrade has no mark,
  and is delivered.
