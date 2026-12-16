---
status: accepted
build: [2884]
---

# A Sending domain that carries both kinds of mail gets advice, not a rule

> Extends [[0005-transactional-send-surface]] (the
> surfaces share a Sending domain's reputation).

## Context

Spamhaus and M3AAWG advise a subdomain per kind of mail, so that a complaint about marketing does not
delay a password reset. Any verified Sending domain sends on every surface here, on purpose. A split has a
cost: each domain builds a reputation of its own, and one with little mail builds none.

## Decisions

- **The Sending domain's page advises a separate domain for marketing** when the domain sent both
  Transactional and marketing email in the last 30 days and more than 50,000 emails in all.
- **It is advice.** No send is refused, no item Needs attention and no step of the Setup checklist asks for
  it: one domain is not a fault, and an item nobody has to act on would stand for good.
- **The threshold is fixed, and ours.** No mailbox provider publishes one.

## Considered options

- **A Needs attention item.** The page lists what needs action now.
- **Refusing marketing from a domain that sends Transactional mail.** It overrides a choice that is the
  sender's.
