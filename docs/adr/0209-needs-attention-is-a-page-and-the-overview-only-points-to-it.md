---
status: accepted
build: [2191, 2192, 2193]
---

# Needs attention is a page, and the overview only points to it

> **Amended by [[0214-the-overview-points-to-needs-attention-in-an-alert]]:** the overview's pointer
> is an alert in the theme's colour, still one sentence with the count that names no item.

> **Amended by [[0275-one-alert-above-the-page-and-attention-in-the-navigation]]:** the overview no longer
> points to the page, and the badge is yellow.

> **Amended by [[0219-needs-attention-sits-at-the-foot-of-the-navigation]]:** the entry sits at the
> foot of the Workspace navigation, above the settings, no longer right below the overview.

> Amends [[0073-the-overview-leads-with-what-needs-attention]] (Needs attention as the overview's
> first block) and [[0187-what-needs-attention-reaches-a-webhook-endpoint-that-asks-for-it]] (which
> kinds are blocked).

## Context

ADR 0073 made Needs attention the overview's first block: every item a row with an icon in its
severity's colour, a sentence that carries the fact, what follows from it and how to fix it, the
names of a grouped row's objects below it, and the link to where it is fixed. With 17 kinds across
Sending domain DNS, provider accounts, limits, Broadcasts and Automations, Webhook endpoints and the
postal address, the block grew long and loud: the DMARC row alone is two sentences and a line of
domains, a disabled Webhook endpoint lists its URL, and nothing caps the rows. The problems a
marketer has to solve are of very different kinds, and a summary on the landing page cannot explain
them all.

The severities were never defined, and two kinds sat lower than what they do: a Workspace without a
postal address sends no marketing email at all, yet was a `notice`, last in the list and absent from
the webhook events; a Sending domain without DMARC has its bulk mail rejected or spam-foldered by
Gmail and Yahoo, and was a `notice` too.

## Decisions

- **Needs attention is a page of the Workspace**, `/workspaces/$workspaceId/attention`, with an
  entry right below the overview in the Workspace navigation. The entry is always there; while the
  page holds rows it carries their count in a neutral badge, the same whatever the severity. With no
  item the page says nothing needs attention: the "no all-good box" rule of ADR 0073 is the
  overview's, and a page reached from the navigation must say why it is empty.
- **The overview only points to it.** While at least one item is open, the overview's first line is
  one neutral sentence with the count and a link to the page ("3 things need your attention"); it
  names no item, has no card and no colour, and is absent while nothing is open.
- **The count is the page's rows**, not the API's items: three Sending domains without DMARC are one
  row and count one. The badge, the overview and the page group the items the same way.
- **One list, no colour.** The page lists the rows in the order the API gives (by severity, then the
  oldest first), in a single accordion. Severity reaches the console as
  that order alone.
- **Each kind has a title and a detail.** The title says what is wrong in one short sentence; the
  detail says what follows and how to fix it. All titles stay visible. The first row opens on entry, and opening another closes the previous one.
  The expanded row shows its detail, its action and every affected object. Each object links to its
  own page where it has one.
- **Severity is what happens to sending now**: `blocked`, some mail does not go out at all;
  `degraded`, mail goes out later, in part or at risk; `notice`, sending is not hurt now (something
  failed or switched itself off). Read against it, `postalAddressMissing` is `blocked` and
  `sendingDomainNotBulkReady` is `degraded`; every other kind keeps its severity.
- **A missing postal address is about the Workspace.** As a `blocked` item it needs an object for
  ADR 0187's `needs_attention.opened` and `.resolved`; its object is the Workspace, as for a
  suspension. The Send cap's item keeps no object: it stays `degraded` and is not published.

## Considered options

- **A shorter block on the overview** (at most three `blocked` or `degraded` rows, titles only, then
  "All N"): rejected, a summary of rows still has to explain each kind in a line; the overview only
  needs to say that there is something to fix, and the page explains it.
- **Colour by severity on the badge and the rows**: rejected, it alarms a marketer over a disabled
  Webhook endpoint as much as over stopped mail; the order already puts what stops mail first.
- **Sections by severity or by area, with a filter**: rejected for now, few items are open at once
  and the link of each row already names its area.
- **Recommendations on the same page** (ADR 0164): rejected, a Recommendation has a state and is
  dismissed, while an item of Needs attention is a live fact that cannot be; a dismissable advice next
  to a blocker teaches to skip both.
