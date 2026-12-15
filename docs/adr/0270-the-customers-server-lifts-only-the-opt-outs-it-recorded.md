---
status: accepted
build: [2831]
---

# The customer's server lifts only the opt-outs it recorded

> **Amended by [[0277-an-opt-out-is-an-action-and-never-a-custom-field]]:** an opt-out an Action recorded has the
> `via` `action`; an API token does not lift it, and it takes over an `api` one.

> Amends [[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]] (one exception to
> "only the person lifts a refusal"), [[0016-mcp-surface-projection-of-external-api]] (the rule stays whole
> for agents) and [[0213-a-channel-state-is-one-value-and-opt-outs-are-seen-through-the-contact]] (a new `via`).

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

- **An opt-out recorded by an API token carries a `via` of its own, `api`.** Today it is written `manual`,
  as a Member's is. What a Connection records stays `manual`.
- **An API token may lift an email opt-out whose `via` is `api`**, of the Sending source it names, one
  Destination at a time. Every other opt-out is refused with a 409 that says how the person stopped, so
  the customer's page can tell them how to come back.
- **The person's refusal is never lifted this way**: a link, a mailbox provider's one-click button, a
  stop in the Channel. Neither is a Member's opt-out or an imported one, whose origin the server does not
  know.
- **A later opt-out by another route takes over an `api` one.** Someone who cleared the box and then
  pressed Unsubscribe in an email has refused in their own hand, and the standing Unsubscribe takes that
  `via`. Today a repeated opt-out changes nothing. An `api` opt-out never takes over another.
- **An opt-out carried to a new address keeps its `via`** (ADR 0265), so changing an address opens no way
  round.
- **The lift is recorded** as `email.resubscribed` with its source and the `via` `api`. It enrolls nobody
  again and changes no Broadcast's unsubscribe count, as a return on the Preference page does.
- **It lifts no Suppression and records no Confirmation.** Where confirmed opt-in is on, an address that
  left everything still needs one.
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
- **A signed link to the Preference page for a signed-in user.** It would cover the opt-outs this
  decision leaves to the person. It treats a session of the customer's as proof of the address, and the
  page is not built yet, so it is left for later.

## Consequences

- A person who unsubscribed in an email and later ticks the box still has to return through the Preference
  page. The customer's page learns this from the 409 and from the Contact's consent.
- A token handed to an agent by hand can call the operation. The damage is bounded by what that server
  itself recorded.
- The comment in the contract that forbids a resubscribe operation names this exception.
