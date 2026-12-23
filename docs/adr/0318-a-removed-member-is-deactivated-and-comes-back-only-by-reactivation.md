---
status: accepted
build: [3312]
---

# A removed member is deactivated and comes back only by Reactivation

> **Amended by
> [[0325-a-join-link-ends-with-its-creators-access-and-a-join-domains-notices-move-only-when-it-is-turned-on]]:**
> a Join link ends when its creator is Deactivated or removed, and a Join domain's notices move
> only when the switch is turned on.
>
> **Amended by [[0354-invitations-and-a-join-link-work-only-while-their-author-may-invite]]:** the
> pending Invitations of a member who may no longer invite end too.

Amends [[0050-a-user-deletes-themself-at-once-and-the-audit-log-keeps-their-name]] and
[[0051-a-workspace-admits-users-by-a-verified-join-domain]].

An Owner or Admin who removed a member deleted the Membership, and nothing remembered the decision.
With a Domain join the person came back by proving the address again, a cost ADR 0051 accepted, and
with the Join link of [[0317-the-team-page-admits-people-by-invitations-a-join-link-and-join-domains]]
they would come back by following a link that is still valid. Zulip, Slack and Linear deactivate a
removed member instead, and only an admin brings them back; Mattermost alone lets its team link
revive one. None of the products we read keeps a ban list.

## Decisions

- **Removal is Deactivation.** What an Owner or Admin does to another member keeps the Membership
  and marks it deactivated, with who did it and when. A **Deactivated member** has no access to the
  Workspace: it leaves their Workspace list, the Two-factor requirement no longer counts them, and
  they do not count as an Owner. Its rules are removal's: `members:manage`, `owners:manage` for an
  Owner, never the only Owner, under the lock of the Workspace's Owner rows.
- **Deactivation revokes what the Membership held.** The member's Personal tokens and Agent
  connections in the Workspace are revoked at once, as removal did. Invitations they sent stay valid,
  as after User deletion.
- **Only Reactivation brings a Deactivated member back.** Reactivation, under the same Permissions,
  returns the Membership with the Role it had; the tokens and connections are made anew. A Join link
  and a Domain join admit nobody whose Membership is deactivated, and show them "Your access to this
  Workspace was removed. Ask an Owner or Admin." An Invitation to their address is refused with
  "Reactivate instead", and a bulk invite skips the address and names it beside the existing
  members. This tells the inviter nothing new: the Members list shows the Deactivated member.
- **Delete for good ends it.** A Deactivated member's row has Delete for good, under the same
  Permissions, which deletes the Membership; the person can then join again like anyone. Nothing
  deletes it on a timer.
- **Leaving and User deletion still delete.** A member who leaves overrides no one's decision, so
  their Membership is deleted and they may come back. User deletion deletes every Membership of the
  User, deactivated ones included, and the address signs up again as a new User (ADR 0050).
- **The Members list keeps them.** A Deactivated member stays in the list after the active ones,
  marked Deactivated, with Reactivate and Delete for good. Their Role cannot be changed while
  deactivated.
- **Audit.** `membership.deactivate`, `membership.reactivate` and `membership.delete` (Delete for
  good and Leaving) name the actor and the member, with the Role in the diff.

## Considered options

- **Keep deleting, and let a removed member come back** (Mattermost). Rejected: a valid Join link or
  a Domain join would undo an Owner's decision without them.
- **A ban list of addresses.** Rejected: no product we read keeps one, and a ban on an address is
  undone by another address.
- **Delete a Deactivated member after a period** (GitHub keeps a removed member's data for three
  months). Rejected: one more job for what Delete for good does on request.

## Consequences

- ADR 0051's accepted cost "a removed member who later confirms another address on the domain
  rejoins" is gone for the same User. A person who signs up as a new User with another mailbox on
  the domain still joins: telling them apart would need the ban list rejected above.
- A Deactivated member's name and address stay in the Workspace until Delete for good or their User
  deletion.
