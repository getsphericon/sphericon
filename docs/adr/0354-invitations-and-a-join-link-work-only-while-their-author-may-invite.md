---
status: accepted
build: done
---

# Invitations and a Join link work only while their author may invite

> Amends [[0050-a-user-deletes-themself-at-once-and-the-audit-log-keeps-their-name]] (a pending
> Invitation outlived its sender),
> [[0318-a-removed-member-is-deactivated-and-comes-back-only-by-reactivation]] (Invitations a
> Deactivated member sent stayed valid) and
> [[0325-a-join-link-ends-with-its-creators-access-and-a-join-domains-notices-move-only-when-it-is-turned-on]]
> (a Join link outlived its creator's Role).

## Context

Whoever sends an Invitation is shown its link ([[0158-an-invitation-link-verifies-an-address-but-proves-nothing]]),
so the link stays with them after they lose access. An admin who was Deactivated could open an unused
one within its 7 days and come back as another User, an admin again if they had invited one. The Join link ended with its creator's
access, but not when their Role was lowered, and kept admitting people for up to 30 days.

## Decision

- **A pending Invitation and a Join link end when their author may no longer invite** (`members:manage`):
  at a Deactivation, at Leaving, at User deletion, and at a change to a Role without the Permission. They
  end in the same transaction, audited as `invitation.revoke` and `join_link.revoke` with the system as
  the actor. Getting the right back does not bring them back; another manager invites the address again.
- **A pending Invitation to the member ends with them.** At the same Deactivation, Leaving, deletion for
  good or change of Role, a pending Invitation to the member's own address ends too, audited the same way.
  They joined another way and hold its link, and the Role it gives was decided before the change that
  took a Role away. User deletion leaves it: it takes no Role away, and the address may sign up again.
- **Whoever resends an Invitation becomes its author**, since they are shown its new link, as inviting the
  address again already did.
- **A Deactivated member's token is refused by the Membership too**, not only because the Deactivation
  revoked it, and the Deactivation deletes the authorization codes that were still to become an Agent
  connection.

- **The right is read again where it is used.** The Admission decides a Role before the operation's
  transaction. Every change of a Membership takes the Workspace's lock, as inviting and creating a
  Join link do; Invite, Resend and the creation of a Join link then read the author's Membership again,
  locked for share, and every change of another member reads its caller's. So the two sides take
  turns: what the author made is there for the change to end, or the author is refused. User deletion
  takes no Workspace lock and is held by the row lock alone.

## Considered options

- **Keep the Invitations and let an Owner revoke them by hand.** Rejected: nothing tells the Owner which
  of them the member still holds the link of. GitHub, GitLab and Sentry cancel them too.
- **Check the author at each use, and end nothing.** Rejected: the list would show Invitations that do not
  work, and a Reactivation would silently bring old links back.
- **Hide the link from whoever sends it.** Rejected: an Instance without outbound mail invites by it.
