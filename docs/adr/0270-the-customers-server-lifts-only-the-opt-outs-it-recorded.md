---
build: [2831]
---

# The customer's server lifts only the opt-outs it recorded

> Builds on [[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]] (one exception to "only
> the person lifts a refusal"), [[0016-mcp-surface-projection-of-external-api]] (the rule stays whole for agents)
> and [[0213-a-channel-state-is-one-value-and-opt-outs-are-seen-through-the-contact]] (a new `via`).

## Context

A customer's product often has an account page with a box for marketing email. Clearing it works: the
customer's server records an Unsubscribe through `/api`. Ticking it again does not. Only the person lifts
an opt-out, on the Preference page or by a confirmation email (ADR 0121), so the box reads on and no mail
goes. The person said yes, in a place where they were signed in, and the app has no way to hear it.

The API cannot prove that a person asked, which is why ADR 0121 refused this. Evidence sent with the
request does not change that: its wording and its time are the caller's, and a time after the opt-out is
always available to whoever wants one.

What the app does know is who recorded the opt-out. A box the customer's server cleared can be ticked by
the same server with no more trust than clearing it took.

## Decisions

- **An opt-out recorded by an API token carries a `via` of its own, `api`.** What a Connection records is
  `manual`, as a Member's is.
- **An API token may lift an email opt-out whose `via` is `api`**, of the Sending source it names, one
  Destination at a time. Every other opt-out is refused with a 409 that says how the person stopped, so
  the customer's page can tell them how to come back.
- **The person's refusal is never lifted this way**: a link, a mailbox provider's one-click button, a
  stop in the Channel. Neither is a Member's opt-out or an imported one, whose origin the server does not
  know, or one a Rule or an Automation recorded (`action`): the Event that fired it may be the person's own
  word ([[0277-an-opt-out-is-an-action-and-never-a-custom-field]]).
- **A later opt-out by another route takes over an `api` one.** Someone who cleared the box and then
  pressed Unsubscribe in an email has refused in their own hand, and the standing Unsubscribe takes that
  `via`. An `api` opt-out never takes over another.
- **An opt-out carried to a new address keeps its `via`** (ADR 0265), so changing an address opens no way
  round.
- **The lift is recorded** as `email.resubscribed` with its source and the `via` `api`. It enrolls nobody
  again and changes no Broadcast's unsubscribe count, as a return on the Preference page does.
- **It lifts no Suppression, records no Confirmation and verifies no address.** A Contact whose consent is
  required still needs a Confirmation after leaving everything
  ([[0428-marketing-email-goes-only-to-a-verified-address]]).
- **Email only, and not over MCP.** On SMS and Telegram a stop is undone in the Channel. The operation is
  not a tool, so an agent's Connection has none.

## Considered options

- **Lifting any opt-out on evidence of later consent.** The evidence is the caller's word, and one token
  could return everyone who ever pressed Unsubscribe.
- **Mailing the person a link at the server's request.** It mails people who asked for no mail on the word
  of the party they refused, which ADR 0013 declines, and asks a second step of someone who just ticked a
  box.
- **No way back, with the box showing the true state.** Reading the state works today and stays useful. It
  leaves a person who said yes without mail.
- **A signed link to the Preference page that a signed-in user widens with.** It would cover the opt-outs this
  decision leaves to the person, but it treats a session of the customer's as proof of the address. The
  server's link to the page only narrows
  ([[0278-a-customers-server-gets-a-preference-page-link-that-only-narrows]]).

## Consequences

- A person who unsubscribed in an email and later ticks the box still has to return through the Preference
  page. The customer's page learns this from the 409 and from the Contact's consent.
- A token handed to an agent by hand can call the operation. The damage is bounded by what that server
  itself recorded.
