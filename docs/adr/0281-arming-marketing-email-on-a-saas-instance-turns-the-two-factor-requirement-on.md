---
status: accepted
build: [2883, 2885]
---

# Arming marketing email on a `saas` Instance turns the Two-factor requirement on

> Amends [[0020-session-expiry-epoch-and-two-step-login]] and
> [[0052-a-passkey-replaces-the-password-and-the-second-factor]] (the Two-factor requirement is a Workspace's
> choice), in the shape of [[0268-marketing-email-on-a-saas-instance-is-armed-after-a-person-states-the-list-consented]].

## Context

A stolen account that can mail a list spends the reputation of everyone who sends through the Instance.
Spamhaus asks a sending platform to require multi-factor authentication of its customers. The Two-factor
requirement exists, and it is off until an Owner or Admin turns it on.

## Decisions

- **The first arming of marketing email turns the requirement on**: the act that
  [[0268-marketing-email-on-a-saas-instance-is-armed-after-a-person-states-the-list-consented]] asks the
  Consent statement for. The act itself is not refused.
- **For every member of the Workspace**, not its Owners alone: any member who may send can do the harm.
- **It stays on.** On a `saas` Instance a Workspace that has armed marketing email cannot turn it off.
- **The requirement is otherwise the same**: a Second factor or a Passkey meets it, and a member has the
  7-day grace period. Agent connections and Personal tokens follow their User's current Membership
  access (ADR 0061). After grace they require the User to hold a Second factor or Passkey. Scoped
  Workspace API tokens follow their own access policy.
- **Every member is told by a Notice**, and the Audit log has an entry that names the arming.
- **A Workspace that armed marketing email before this is built gets it on the upgrade**, with the same
  Notice and grace period.
- **A self-hosted Instance changes nothing**: there it remains the Workspace's choice.

## Considered options

- **Owners only.** An Admin's stolen session sends as much.
- **At sign-up.** It stands before anything that could do harm, in front of people who are only looking.
- **Refusing to arm until every member has enrolled.** One absent member would stop the Workspace's mail.
