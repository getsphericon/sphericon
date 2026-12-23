---
status: accepted
build: [3367]
---

# A Join link ends with its creator's access, and a Join domain's notices move only when it is turned on

Amends [[0317-the-team-page-admits-people-by-invitations-a-join-link-and-join-domains]] and
[[0318-a-removed-member-is-deactivated-and-comes-back-only-by-reactivation]].

> **Amended by [[0354-invitations-and-a-join-link-work-only-while-their-author-may-invite]]:** a
> Join link also ends when its creator's Role may no longer invite.

## Context

A Deactivation revoked the member's tokens and Agent connections but not the Join link they had made:
the link kept admitting anyone for up to 30 days, from wherever they had pasted it. The member told of
each Domain join was whoever last saved the switch, not whoever turned it on, so another Admin saving the
team settings took the notices over without knowing.

## Decisions

- **A Join link ends when its creator is Deactivated or removed**, in the same transaction, audited as
  `join_link.revoke` with the system as the actor. The Deactivation and removal dialogs say so. A member
  who manages the team makes a new one in one step.
- **The member told of each Domain join changes only when the switch goes from off to on**, together with
  their choice to be told. Saving the switch while it is on changes neither. That member stops the notices
  by turning the switch off and on again unticked; nobody else can stop them for them.
