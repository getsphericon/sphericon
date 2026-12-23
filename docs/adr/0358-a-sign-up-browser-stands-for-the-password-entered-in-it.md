---
status: accepted
build: done
---

# A Sign-up browser stands for the password entered in it

> Amends [[0030-email-verification-gates-access]] (the Sign-up browser's value, who sets it, what the link carries)
> and [[0223-sign-up-shows-when-verification-mail-can-be-requested-again]] (a request of the link binds no browser).

## Context

ADR 0030 keeps the password of a Sign-up only when the verification link is opened in the browser that signed
up, which a random cookie marks and the link names by its hash. A person who signs up on one device and signs
in on another enters the right password there, asks for the link, opens it in the same browser and is asked to
choose a password again. The random value also says where a Sign-up happened, not which password is stored,
while what the rule needs is that whoever proves the address knows the password that goes live.

## Decisions

- **The cookie's value is derived from the stored password hash**, with a key of the Instance. It is the proof
  that the password now stored was entered in this browser, and it ends when another password replaces it. It
  names no User and looks the same for a Taken address, whose value stands for a hash nobody stores (ADR 0031).
- **A sign-in sets it as the Sign-up does.** A right password of an Unverified User answers the outcome
  `unverified`, beside `session` and `challenge`, with the cookie; it is no longer a 403.
- **The link carries nothing of the browser**, and a request of it reads no cookie. Any link that works keeps
  the password where the cookie matches and asks for a new one anywhere else, so a link requested from one
  device can be opened on the one that signed up.

## Consequences

- A cookie set before this change matches nothing: its browser is asked for a password once.
- An address signed up twice keeps only the browser of the latest password.

## Considered options

- **A sign-in that sets a random cookie, as the Sign-up did**: rejected, it would replace the cookie the first
  mail trusts, and the value would still say nothing of the password stored.
- **Keep the password whenever the link is opened after a sign-in, by a session of its own**: rejected, an
  Unverified User holds no session (ADR 0030).
