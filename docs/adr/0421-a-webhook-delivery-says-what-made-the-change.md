---
status: accepted
build: done
---

# A webhook delivery says what made the change

> Amends [[0420-a-webhook-endpoint-leaves-out-the-changes-of-the-api-tokens-it-names]] (which requests leave a mark, and
> that the payload does not carry it) and [[0345-a-webhook-endpoint-keeps-its-deliveries-and-redelivers]] (the body of a
> delivery).

## Context

A receiver of webhooks cannot tell who made the change it hears of. An opt-out has its `via`, which says `api` for
every token alike, and most other events say nothing. A receiver that also writes over `/api` wants to know its own
changes from those of the customer's other systems, and a person's own opt-out from one a User recorded.

What others put into the payload, read on 2026-12-29:

| Who                                                                   | What the payload says                                                       |
| --------------------------------------------------------------------- | --------------------------------------------------------------------------- |
| [Pipedrive](https://pipedrive.readme.io/docs/guide-for-webhooks-v2)   | `change_source`, `app` or `api`, beside a `user_id`                         |
| [ActiveCampaign](https://developers.activecampaign.com/page/webhooks) | `initiated_from`: `system`, `public`, `admin`                               |
| [Brevo](https://developers.brevo.com/docs/marketing-webhooks)         | `api_key_name`, on two events                                               |
| [Stripe](https://docs.stripe.com/api/events/object)                   | `request.id`, null when the change was automatic                            |
| [Linear](https://linear.app/developers/webhooks)                      | `actor`: a User with a name and an email, an OAuth client or an Integration |

## Decisions

- **Every delivery carries `changeSource`**, of one shape on every event type: the `kind`, and `apiTokenId`, which is
  null for every kind but `api_token`. It is on the envelope and not in `data`, so an Audit entry, a Needs attention
  change and a Suppression change have it too.
- **The kinds are eight**: `contact` (the person themselves, known or not), `user` (a User in the console),
  `api_token`, `organization_token`, `personal_token`, `agent_connection`, `staff` (the platform's own staff) and
  `system` (the app itself, or a Provider or another connected service that reported it). They are an open enum, as the
  kinds of Needs attention are: a later release may add one, and that breaks no receiver.
- **Only an API token is named, by its id**, the one `/api` shows. A receiver that writes with a token knows the id, and
  the id survives a rename.
- **A User is never identified**, neither behind `user` nor behind a Personal token or an Agent connection, and a staff
  member is not either ([[0022-audit-log-ee-captured-at-scoped-client]]). An `audit.entry` goes on naming its actor in
  `data`: that is what the entry is for, and an endpoint gets it only by selecting it.
- **What answers a change is a change of its own.** The source is what the request publishes in its own transaction, a
  subscriber's events included, as in ADR 0420. What a job publishes later is `system`: the Action of a Rule, a Step
  of an Automation, and the rest of a request's work done in the background, such as a bulk Erasure.
- **The person's own change is `contact` whoever brings it.** A message to a bot, a reply to a text and a block arrive
  in a Provider's callback, and the person made them. A Delivery notice (a bounce, a complaint) is the Provider's
  report, and is `system`. So is what a connected service sends about its own objects.
- **One mark on the envelope serves both decisions.** `events.ChangeSource` holds the kind and the token, the endpoint's
  list goes on reading the token alone, and what an endpoint leaves out does not change.
- **`via` stays.** It says how an opt-out was made, and is in the Event log, a Condition and a Contact's activity, where
  the source is not.

## Considered options

- **A kind for a Rule, an Automation and a Provider each.** The event type says most of it already
  (`automation.enrolled`, `email.bounced`), and a receiver that wants to skip what the app does needs one word. The open enum
  leaves room for them.
- **The token's name.** It changes, two tokens can share it, and it is a note its owner wrote for the Workspace, not
  for a receiver.
- **The User behind a token.** It would put a person's identity into every delivery to answer a question about systems.
  The Audit log answers it.
- **The first source on an event published in answer.** A receiver would read `api_token` with its own id on a tag that a
  Rule added, and drop a change it does not know of.
- **A closed enum.** Every new kind would break the receivers that validate.

## Consequences

- The body is stored with the delivery, so a Redelivery sends the source the first one had, even after the token was
  revoked.
- An event queued before the upgrade has no kind: it says `api_token` when it carries a token, and `system` otherwise,
  also for a change a person or a User made.
- A new surface, or a new way to act for somebody, has to mark its context; one that does not is `system`, and an
  operation of the console's API that a recipient calls outside the paths of the recipient's pages is `user`. The switch over
  the surfaces is exhaustive, so a new surface is asked by the linter.
- A link that software opens says `contact`, since the request is the only thing known; `machine` in `data` tells it apart.
