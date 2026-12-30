---
build: [3312, 3367]
---

# The Team page admits people by Invitations, a Join link and Join domains

An Owner bringing a team in met three gaps. The Team page invited one address at a time. Nothing
let them hand one link to a group. And the Join domain, the one way to admit a whole company, sat on
Security, where nobody looking at Team found it. This ADR puts every way into a Workspace on the
Team page and adds the two missing ones, following what most products that have them do: Zulip,
Mattermost, Discourse, Slack, Notion, Linear and Figma for the link, Zulip, Mattermost, PostHog,
Brevo and Linear for the bulk invite.

## Decisions

- **The Team page has three tabs: Members, Invitations and Access**, each with an address of its own, as the invite
  form has ([[0348-every-add-has-an-address-and-a-search-param-never-picks-the-screen]]). Access holds the Join link,
  for `members:manage`, and the Join domains with the Domain join switch, for
  `join_domains:manage`, as Mattermost's Team Settings > Access holds its invite code and allowed
  domains. Security keeps the Two-factor requirement only. The Join domain was on
  Security, and is no longer: it admits people, and Team is where an Owner looks for who gets
  in. No product we read links its members page to its domain setting; we put both on one page
  instead.
- **One invite takes several addresses and one Role.** The invite form takes addresses separated by
  commas, spaces or new lines, and one Role for all of them. `SiteInvitationsCreate` takes the list
  and replaces the one-address operation. The server checks every address first: one that is not a
  single plain address refuses the whole request, on that address's index. Duplicates after
  normalization count once. An address that already has a Membership is skipped and named in the
  answer. Every other address is invited, or its pending Invitation renewed, as today, and the
  answer carries each one's Invitation link to copy. An Organization Owner may invite to several Workspaces by
  one Invitation, with a Role in each ([[0411-every-workspace-belongs-to-an-organization]]).
- **An Invitation link is shown once, and a pending Invitation is resent.** The link of one Invitation is shown
  only when it is created, as today. A pending Invitation's row has Resend, which renews it (a fresh link that
  ends the old one), mails it, shows the new link once to copy, makes whoever resent it its author
  ([[0354-invitations-and-a-join-link-work-only-while-their-author-may-invite]]) and counts against the daily
  limit below. Zulip, Slack, Mattermost, Mautic and Notifuse offer resend and revoke only; Discourse and PostHog
  alone copy the link again.
- **An Organization invites at most a daily number of addresses**, over all its Workspaces: per Workspace, each
  new Workspace would raise it. Every issue of an Invitation (a create, a renewal and a Resend) in the last 24
  hours counts, whatever became of the Invitation after, against
  `SPHERICON_INVITATIONS_PER_ORGANIZATION_PER_DAY`, 100 by default (Zulip's number). A request that would pass
  it is refused whole, saying how many remain. Every Invitation mails a stranger from the System sender, so the
  limit is the Instance's and no Owner can raise it. Zulip, Mattermost, Discourse, PostHog, GitHub and Mailchimp
  all cap invitations.
- **A Join link is one shared link that admits anyone who follows it, as a `member`.** A Workspace has none
  until someone with `members:manage` creates it, and at most one at a time. It expires 30 days after it is
  created (Slack's term; Zulip, Rocket.Chat and Discourse expire theirs too), has no use limit, and is revoked
  or replaced by a new one at any time, which ends the old one at once. It also ends when its creator is
  Deactivated or removed, or gets a Role that may not invite
  ([[0354-invitations-and-a-join-link-work-only-while-their-author-may-invite]]), in the same transaction, audited
  as `join_link.revoke` with the system as the actor: otherwise it keeps admitting anyone for up to 30 days, from
  wherever its creator pasted it. The Deactivation and removal dialogs say so, and a member who manages the team
  makes a new one in one step.
  Its Role is always `member`, as in four of the five products that say: a leaked link must not hand out admin.
  Its token is stored encrypted under the Encryption key, not hashed, so the invite dialog and the Access tab
  show it again to copy, as Zulip, Mattermost, Discourse, Rocket.Chat and Notion do; none of the products we
  read stores a shared link hashed.
- **Following a Join link joins only a Verified User.** A Verified User who is signed in joins at once. A new
  person signs up or signs in from the link, and the Membership is made when the address is verified (the verify
  link, or a Sign-in provider's proof), as Zulip and Discourse do; on an Instance with verification off it is
  made at sign-up. The link is checked again then: one revoked, replaced or expired in between admits nobody,
  and what is left of the sign-up is what the Instance's sign-up switch says of one without a link: on an open
  Instance the person verifies as an ordinary new User with a Workspace of their own, and on a closed one the
  verification is refused, the link having been all that let them in, and the Unverified User is left for the
  prune of stale ones. The link a person joins by is the one of the step that proves their address, never one an
  earlier, unproven Sign-up stored: a repeated Sign-up replaces it with its own, none included; the verification
  link of a Sign-up keeps that Sign-up's; a password reset carries none; and a provider's take-over carries the
  one its sign-in began from. A reset or a take-over that drops a stored link is admitted like a new User
  without one, so a closed Instance that would admit them no other way refuses it (`signup_closed`), and they
  follow the Join link again. Like an accepted Invitation, a join by link makes no first Workspace of the
  person's own. It proves no address beyond what the sign-up proved, so it is no Domain join step (ADR 0158). A
  suspended Workspace or one in its deletion window admits nobody.
- **A Join link opens a closed sign-up, behind the bot check.** ADR 0237 lets a closed sign-up admit
  what an Owner already allowed: an Invitation, and a provider-proven address on a Join domain. A
  Join link is such an allowance, and Zulip, Mattermost and Discourse let their links create
  accounts on an instance closed to open sign-up. Unlike an Invitation it names no address, so
  anyone holding it can trigger it, and ADR 0237's bot check guards its sign-up as it guards every
  open one.
- **A join by link is a Membership of source `link`.** It is audited as `membership.link_join`, with
  the joiner as the actor and the link's creator in the diff. Creating, replacing and revoking the
  link are audited as `join_link.create` and `join_link.revoke`.
- **The member who opened the way is told who came in.** A join by link sends a Notice to the member who created
  the link, and a Domain join to the member who last turned Domain join on, naming the person and the way in,
  one Notice per join. Each of them chose it with a "Tell me when someone joins" box, ticked by default, when
  creating the link or turning the switch on, and the Workspace keeps that choice with the link and with the
  switch. The member told of a Domain join, and their choice, change only when the switch goes from off to on.
  That member stops the Notices by turning the switch off and on again unticked; nobody else can stop them for
  them. When that member has left, nobody is told. The joiner is not mailed. Every product that says anything
  about this tells someone once per join, and none sends a digest: the inviter in Zulip, Discourse and Slack,
  everyone present in Mattermost and PostHog, and four of the five let it be turned off. Slack's link creator
  ticks the same box.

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
- **A Notice to every member holding `members:manage`.** Rejected: a Domain join on a company of
  three hundred would mail each Owner and Admin three hundred times, and only two products tell
  more than the inviter.
- **No Notice, the members list and the Audit log only.** This was the rule for a Domain join, and we dropped it:
  every product that answers tells someone.
- **A Domain join tells whoever last saved the switch.** We did this and dropped it: another Admin who saved the
  team settings took the Notices over without knowing.
- **A daily limit of invited addresses per Workspace.** We did this and dropped it: each new Workspace would raise
  it.

## Consequences

- An Instance with no outbound mail admits a team by one Join link instead of one copied Invitation
  link per address; the copied Invitation link stays for inviting one address.
- A member removed by an Owner or Admin cannot come back through the Join link or a Domain join:
  [[0318-a-removed-member-is-deactivated-and-comes-back-only-by-reactivation]].
- None of the eleven email marketing products we read has a shared invite link. Ours exists because
  a Workspace is a team's workspace, as in the team products that have one.
