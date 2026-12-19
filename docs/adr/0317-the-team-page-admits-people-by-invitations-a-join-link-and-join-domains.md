---
status: accepted
build: [3306, 3307, 3308, 3309]
---

# The Team page admits people by Invitations, a Join link and Join domains

Amends [[0051-a-workspace-admits-users-by-a-verified-join-domain]],
[[0220-the-settings-sidebar-is-flat-and-ordered-by-first-setup]] and
[[0237-sign-up-follows-the-mode-and-a-bot-check-guards-what-anyone-can-trigger]].

An Owner bringing a team in met three gaps. The Team page invited one address at a time. Nothing
let them hand one link to a group. And the Join domain, the one way to admit a whole company, sat on
Security, where nobody looking at Team found it. This ADR puts every way into a Workspace on the
Team page and adds the two missing ones, following what most products that have them do: Zulip,
Mattermost, Discourse, Slack, Notion, Linear and Figma for the link, Zulip, Mattermost, PostHog,
Brevo and Linear for the bulk invite.

## Decisions

- **The Team page has three tabs: Members, Invitations and Access.** Access holds the Join link,
  for `members:manage`, and the Join domains with the Domain join switch, for
  `join_domains:manage`, as Mattermost's Team Settings > Access holds its invite code and allowed
  domains. Security keeps the Two-factor requirement only. ADR 0220's "the Join domain stays on
  Security" is reversed: a Join domain admits people, and Team is where an Owner looks for who gets
  in. No product we read links its members page to its domain setting; we put both on one page
  instead.
- **One invite takes several addresses and one Role.** The invite form takes addresses separated by
  commas, spaces or new lines, and one Role for all of them. `SiteInvitationsCreate` takes the list
  and replaces the one-address operation. The server checks every address first: one that is not a
  single plain address refuses the whole request, on that address's index. Duplicates after
  normalization count once. An address that already has a Membership is skipped and named in the
  answer. Every other address is invited, or its pending Invitation renewed, as today, and the
  answer carries each one's Invitation link to copy.
- **A Workspace invites at most a daily number of addresses.** Invitations created or renewed in the
  last 24 hours count against `SPHERICON_INVITATIONS_PER_WORKSPACE_PER_DAY`, 100 by default (Zulip's
  number). A request that would pass it is refused whole, saying how many remain. Every Invitation
  mails a stranger from the System sender, so the limit is the Instance's and the Workspace cannot
  raise it. Zulip, Mattermost, Discourse, PostHog, GitHub and Mailchimp all cap invitations.
- **A Join link is one shared link that admits anyone who follows it, as a `member`.** A Workspace
  has none until someone with `members:manage` creates it, and at most one at a time. It expires 30
  days after it is created (Slack's term; Zulip, Rocket.Chat and Discourse expire theirs too), has no
  use limit, and is revoked or replaced by a new one at any time, which ends the old one at once.
  Its Role is always `member`, as in four of the five products that say: a leaked link must not
  hand out admin. Its token is stored encrypted under the Encryption key, not hashed, so the invite
  dialog can show it again to copy.
- **Following a Join link joins only a Verified User.** A Verified User who is signed in joins at
  once. A new person signs up or signs in from the link, and the Membership is made when the
  address is verified (the verify link, or a Sign-in provider's proof), as Zulip and Discourse do;
  on an Instance with verification off it is made at sign-up. The link is checked again then: one
  revoked, replaced or expired in between admits nobody. Like an accepted Invitation, a join by link
  makes no first Workspace of the person's own. It proves no address beyond what the sign-up proved,
  so it is no Domain join step (ADR 0158). A suspended Workspace or one in its deletion window admits
  nobody.
- **A Join link opens a closed sign-up, behind the bot check.** ADR 0237 lets a closed sign-up admit
  what an Owner already allowed: an Invitation, and a provider-proven address on a Join domain. A
  Join link is such an allowance, and Zulip, Mattermost and Discourse let their links create
  accounts on an instance closed to open sign-up. Unlike an Invitation it names no address, so
  anyone holding it can trigger it, and ADR 0237's bot check guards its sign-up as it guards every
  open one.
- **A join by link is a Membership of source `link`.** It is audited as `membership.link_join`, with
  the joiner as the actor and the link's creator in the diff. Creating, replacing and revoking the
  link are audited as `join_link.create` and `join_link.revoke`.
- **Members who manage the team are told who joined without an invitation.** A join by link and a
  Domain join each send a Notice to every member holding `members:manage`, naming the person and the
  way in. ADR 0051's "nobody is mailed" is reversed for the Owners and Admins; the joiner is still
  not mailed. Every product that says anything about this tells someone: Zulip, Mattermost,
  Discourse, Slack and PostHog.

## Considered options

- **The Join domains stay on Security, with a hint on Team.** Rejected: it treats the symptom, and
  the hint is one more line to keep true.
- **A standing Join link with an on and off switch, no expiry** (Mattermost, Linear). Rejected for
  the majority's link made on demand with an expiry: a forgotten link stops on its own.
- **A Role chosen per link** (Zulip). Rejected: Zulip is the only one, and `member` is what the
  Domain join grants too.
- **An over-limit invite creates the Invitation without its mail.** Rejected: no product does it, and
  the link to copy would still let a Workspace mass-invite.
- **No bot check on the Join link** (none of the products we read has one). Rejected: ADR 0237's rule
  is ours and holds for everything anyone can trigger.

## Consequences

- An Instance with no outbound mail admits a team by one Join link instead of one copied Invitation
  link per address; the copied Invitation link stays for inviting one address.
- None of the eleven email marketing products we read has a shared invite link. Ours exists because
  a Workspace is a team's workspace, as in the team products that have one.
