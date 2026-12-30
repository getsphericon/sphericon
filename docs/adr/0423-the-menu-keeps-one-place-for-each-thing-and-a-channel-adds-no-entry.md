---
build: [4356, 4357, 4358, 4360]
---

# The menu keeps one place for each thing, and a Channel adds no entry

The main menu had 12 entries and the settings 12 pages, and one subject was in several of them. Consent was in People, in
General and in Privacy and consent. Results and the Control group with its report were in the general settings, away from
every other report. Events were in Live Events, Recent activity, Events and a page no menu named.

Two causes. A setting with no page of its own went to General: of its eight sections, few are about the Workspace itself.
And Analytics had an entry per Channel, with web push and `site` still to come.

The menus of some 30 marketing tools were compared, five of them read in a signed-in account. Where a count is given
below, it is of the tools whose place for the thing was found.

## Decisions

### The rule

- **The main menu is where work is done and figures are read; the settings are what is set once and holds for every send.**
  A report is never in the settings.
- **A Channel never adds an entry.** Channels are tabs of one page.
- **General holds only facts of the Workspace**: its name, postal address, time zone, reporting currency, Attribution window
  and its deletion. A new setting names its page before it is built.

### The main menu

| Entry           | Under it                                                                  |
| --------------- | ------------------------------------------------------------------------- |
| Overview        |                                                                           |
| Broadcasts      |                                                                           |
| Automations     | Automations, Rules                                                        |
| On-site         |                                                                           |
| People          | Contacts, Segments, Suppression list, Tags, Custom fields                 |
| Content         | Templates, Brand kit                                                      |
| Analytics       | Summary, Channels, People, Clicks by link, Events, Results, Control group |
| Activity        | Messages, Live Events                                                     |
| Needs attention |                                                                           |
| Settings        |                                                                           |

- **Rules is under Automations.** No tool compared has simple rules at the top level, and the two that have them keep them
  beside their automations.
- **On-site is one list of all that On-site forms are**: a form, a notice with no field, a Quiz. Eight tools keep a popup that
  asks and one that only tells in one list, two apart, and none gives quizzes a list. The entry is not called Forms, which
  hides the other two, nor Website, which is a Data source here.
- **A Site message and web push are not in On-site.** They are sent to chosen Contacts by a Broadcast or an Automation, as
  email is, and are Channels there.
- **Emails becomes Content**, since the Brand kit serves On-site forms too.
- **Messages has the tabs Sent and Test inbox.** Both answer what went out.
- **In Analytics, Channels has a tab per Channel; People has New, Subscribed and Recently active; Events has the report and
  the feed**, which was in no menu.
- **Results are kept in Analytics, and the Control group is switched on beside its report.**

### The settings

| Group     | Pages                                                       |
| --------- | ----------------------------------------------------------- |
| Workspace | General, Team, Security, Privacy and consent, Audit log     |
| Sending   | Sending providers, Domains, Sending rules, Topics           |
| Connect   | Data sources, Integrations, AI agents, API access, Webhooks |

- **The groups have headings.** The list is no longer short, and the order of the first setup is the Setup checklist's to give
  (ADR 0298).
- **Domains is an entry of its own**, a page with the Sending domains and the Tracking domain. Both are DNS records a person adds in
  one sitting at their registrar. A Sending domain is the sending identity whatever the Integration (ADR 0010), and as
  a section below a table on the Email page it was hidden.
- **API access is one page** with the Workspace's API tokens and the member's own Personal tokens, each saying whose it is and when it
  ends. A Personal token belongs to a Membership, so it cannot leave the Workspace's settings.
- **AI agents is named for what a person connects**, not for the protocol.
- **Sending rules is a page**: the Frequency caps, the Send window and the Send cap, from General.
- **The Consent statement and the Engagement tracking default are in Privacy and consent**, from General.
- **Topics are in Sending.** A Topic groups what is sent and is never an audience. Five tools keep them in the settings, two
  with the audience.

### Addresses

A tab is a link to the address of its page. A page that moves takes a new address with no redirect
([[0330-every-url-follows-resource-routing]]).

## Considered options

- **A flat settings menu in the order of the first setup, with no headings.** We did this and dropped it once the list
  grew.
- **A group of the settings named for developers** (Tracking, API access, Webhooks). Rejected: the person who pastes the snippet, the
  API token and the agent's address is often the only one there.
- **Every page in sight under headings**, as two of the tools read have it. Rejected: 24 rows that scroll in most windows,
  with Settings out of sight.
- **A short menu with the second level as tabs on the page and the settings as cards.** Rejected: a Channel's report has two
  rows of tabs, and Tags or the Suppression list cannot be found from the menu.
- **Forms, Banners and Quizzes as lists of their own.** Rejected: they share the editor, the Display rules and the On-site
  priority by which they compete for one page.
- **A page of all that is live on the site and what wins.** Put off: no tool compared has one across kinds, and a list
  sorted by On-site priority answers most of it.

## Consequences

- The comparison rests on the tools' own documentation, much of it read as search excerpts. No user was asked or watched.
