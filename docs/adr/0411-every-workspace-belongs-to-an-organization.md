---
status: accepted
build: [4123, 4128, 4129, 4130, 4131, 4132, 4133, 4134, 4135, 4136, 4137, 4138, 4139, 4140, 4144]
terms: [Organization Owner, Billing member, Organization audit log]
---

# Every Workspace belongs to an Organization, which holds people and no data

> Amends [[0004-multi-user-workspaces-via-membership]] (access has a second level above the Membership),
> [[0009-usage-metering-and-operator-holds]] (who opens the Account link, and what a Staff hold is set on),
> [[0011-deliverability-rate-metrics]] ("no sub-accounts": the tenant stays the Workspace, and it now has a group above it),
> [[0014-open-core-boundary]] (what is free),
> [[0043-workspaces-have-no-slug-and-are-deleted-softly]] (who creates a Workspace, and the name of the first one),
> [[0050-a-user-deletes-themself-at-once-and-the-audit-log-keeps-their-name]] (when a User may delete themself),
> [[0317-the-team-page-admits-people-by-invitations-a-join-link-and-join-domains]] (an Invitation to several Workspaces, and
> what the daily limit counts) and [[0352-the-sidebar-reads-from-the-workspace-to-the-person]] (the Workspace's menu).

## Context

A User reached any number of Workspaces, and nothing said which of them one party runs. A company with several
brands, or an agency with a Workspace per client, invited each colleague into every Workspace and, worse, had to
remember each one when a colleague left. Whatever is arranged for a party outside the app was arranged per Workspace.

Of the products we read, Customer.io (an account of workspaces), OneSignal and PostHog (an organization of apps or
projects) and Plausible (a team of sites) have such a level, and all of them put people and security there and leave
the data below. Klaviyo, Mailchimp and Notifuse have none; Drip shares only the subscription.

## Decisions

- **Every Workspace belongs to exactly one Organization**, from its creation. The Workspace stays the tenant: its
  Contacts, domains, Integrations, tokens and settings are its own, and two Workspaces of one Organization share
  nothing. The scoped client and every query stay as they are.
- **An Organization is always visible, in every Edition and Mode, and free.** It is a page of its own (General, People,
  Workspaces, and Billing where the Account link is configured), reached from the Workspace's menu, which names the
  Organization above its Workspaces.
- **A `selfhosted` Instance has one Organization.** Every Workspace made there joins it, whoever makes it, and any
  Verified User may make one. Its first Organization Owner is the Instance's first User.
- **A sign-up names the Organization, and nothing else.** After the address is verified, by a password or a Sign-in
  provider alike, one screen asks for its name, filled in from the domain of the address unless that is a free mailbox
  domain. The first Workspace is made with it and is named by the domain ("acme.com" in "Acme"), or
  "Acme workspace" without one: the two names differ, and recipients read the Workspace's name on its confirmation
  and preference pages, so it cannot be "Personal" or "Default". Both are renamed at will. A person who comes by an
  Invitation, a Join link or a Join domain is asked nothing, and names an Organization only when they make a
  Workspace of their own.
- **Two roles, and most people have neither.**
  - An **Organization Owner** sees the people of all its Workspaces, creates Workspaces in it, appoints Organization
    Owners from those people, and Billing members. There is at least one. The role opens no Workspace's data. An
    Organization Owner may make themself an Owner of any of its Workspaces, and that Workspace's Audit log records it:
    a Workspace whose only Owner has left the company is never lost.
  - A **Billing member** opens the Billing page and nothing else. They need no Membership, and may be invited by address.
- **On `saas` only an Organization Owner creates a Workspace in it.** Anyone else who creates one makes it in their
  own Organization, so a client invited to one Workspace adds none beside it. A User who owns several chooses.
- **The Billing page is the Account link**, now opened by Organization Owners and Billing members rather than by a
  Workspace's Owners. Its token names the Organization. The app still knows nothing of what is behind it.
- **People is a list of who is in which Workspace, with which Role**, seen by Organization Owners only. A Workspace's
  Owners and Admins see their own members, as before: the people of one client are not shown to another (ADR 0177
  keeps the same silence).
  - **One Invitation admits to several Workspaces**, with a Role in each. A Workspace still invites on its own.
  - **Deactivate everywhere** is a Deactivation (ADR 0318) in every Workspace of the Organization, recorded in each
    Audit log. Where the person was the only Owner, the Organization Owner who acts becomes one. A person who is an
    Organization Owner loses that role first. Reactivation stays one Workspace at a time.
  - **The daily limit of invited addresses is counted over the Organization**: per Workspace, each new Workspace
    would raise it.
- **An Organization is deleted by its Owner, by typing its name, once it has no live Workspace** and no outside
  service holds the deletion back. Workspaces still in their 30 days can no longer be restored after it, and the
  dialog says so. The Organization of a `selfhosted` Instance is not deleted.
- **The last Organization Owner cannot give up the role or delete themself**: they hand the Organization over to a
  person of one of its Workspaces, who is told, or delete it.
- **A Staff hold may be set on an Organization**, and then holds every Workspace in it, one created later included.
- **Suspension stays a Workspace's.** On `saas` no Workspace is created in an Organization while one of its Workspaces
  is suspended, so that a suspended sender does not go on from the next one; its other Workspaces keep sending.
- **The Organization audit log** records its name, its Organization Owners and its Billing members from the first day,
  since entries cannot be made up later. Reading it is an Enterprise feature, as a Workspace's Audit log is, and that log
  loses nothing: what happens in a Workspace is recorded there.
- **Existing Workspaces of a `saas` Instance are grouped by their oldest Owner.**

## Considered options

- **Keep Workspaces flat and offer to act in the others** when a person is invited or deactivated. Rejected: it eases
  the chore and leaves no place that says who has access to what.
- **Keep the Organization hidden until someone sets it up** (Plausible). Rejected: a flag, a second form of every
  screen and a page people do not find, to spare the rest one entry in a menu.
- **An Organization Owner is an Owner of every Workspace** (Customer.io's Account Admin). Rejected: whoever runs an
  agency's Organization would open every client's Contacts without meaning to.
- **Ask for the Workspace's name at sign-up too.** Rejected: PostHog and Novu ask for the organization alone and make
  what is below it themselves.
- **One name for both.** Rejected: the menu would read "Acme / Acme".
- **A second Organization made by hand, and moving a Workspace between Organizations.** Left for later: nothing here
  stands in their way.

## Consequences

- A Service feed that lists Workspaces also says which Organization each is in, and who its Organization Owners are.
- "Billing" is the one word of its kind the app uses, for this page and this role. The app still describes no plan and no price.
