---
status: accepted
build: none
---

# A Display shares the page with On-site forms by one priority, and a site or a route only puts it off

Amends [[0092-an-on-site-form-shows-once-per-page-view-at-most-and-never-again-after-a-submit]] (the
one overlay and the priority now span Displays),
[[0314-an-on-site-form-shows-on-its-first-trigger-and-only-while-its-conditions-hold]] (its page
conditions are named Page rules) and
[[0322-a-site-message-keeps-one-state-for-every-device-and-ends-for-good]] (how often a Display returns
within a visit, and where on a page).

## Context

A popup On-site form is open, two Site messages want the same Placement, the next route is checkout,
where nothing should show, and the shopper returns the next day. Which Display wins, waits or goes?
Decided in getsphericon/sphericon#3043.

What the products do. Every one offers an overlay (a modal), a lighter message at an edge or a corner
and an inline slot the site names (a Customer.io Position ID, a Braze Banner placement, a CleverTap or
Airship container); none documents a bottom sheet on the web. Who receives (the audience) and where
it shows (URL patterns to include and exclude, a coarse device switch) are separate fields, and
Customer.io checks the page when it would show, leaving the message queued otherwise. One overlay is
on screen at a time with three to five priority levels, and no product lets a higher priority replace
a visible message; the loser is queued (Customer.io, Iterable, Airship) or lost for that trigger
(Braze, MoEngage), and ties go to the first sent, the newest or at random. Only Klaviyo documents a
collision rule between its own forms, and no product one between a personal message and an anonymous
form. Braze and Iterable wait 30 seconds between messages by default. Whether an undismissed message
returns on the next page view splits: Customer.io, Bloomreach and Klaviyo show it again, MoEngage not
on the same page. Only Iterable and Airship let the site pause messages, and Iterable's pause leaves
the visible one on screen. No product documents taking a visible message away because a new route no
longer matches it; Customer.io removes it only when its element leaves the page. Braze and Iterable
close on Escape and on a click outside by default. WCAG 2.2 bans no interstitial, but 2.4.11 (focus
not obscured) and 1.4.10 (reflow) bear on bars and slide-ins and 4.1.3 on a message that does not take
focus; Google and the Nielsen Norman Group prefer a thin dismissible banner to a full-screen one on a
phone.

## Decisions

- **Four Formats, the On-site form's.** A Display is a `popup`, a `slide-in`, a `bar` or `embedded`
  in a Placement. The Format and the Placement are part of the `site` Message content, so a draft
  changes them and Variants may differ in them; a Display needs no Duplicate. No tooltip.
- **Page rules say where, never whom.** A Display's **Page rules** are URLs to include and exclude,
  with their host (a Workspace's sites share one Inbox, ADR 0320), and the device. They are checked
  when the Display would show. They have no audience, schedule, new or returning Visitor, UTM or
  referrer: the sender chose the person, and the Display until is the schedule. They touch neither
  the send, nor Send-eligibility, nor the Inbox item: a person who never opens a matching page
  still has the message in the Inbox. An On-site form's Display rules hold the same Page rules.
- **When on a page.** A `popup` or a `slide-in` Display takes an On-site form's triggers (ADR 0314),
  at once by default; a `bar` and an `embedded` one show when the page loads.
- **One On-site priority for forms and Displays.** The one overlay per page view of ADR 0092 is
  shared by On-site forms and Displays, and so is one `bar` per page view and one occupant per
  Placement, whose names both use. A Display carries an **On-site priority** (`high`, `normal`,
  `low`; `normal` by default) on the scale of a form's. A tie goes to a Display before a form, then
  to the newest send or publish. What is on screen is never replaced; the loser waits for a later
  page view.
- **30 seconds between overlays.** After any overlay closes, form or Display, the next waits 30
  seconds, fixed.
- **How often within a visit.** A `bar` or an `embedded` Display shows on every page view that
  matches until it is done with (ADR 0322). A `popup` or a `slide-in` shows once per visit, on any
  device, and returns on the next visit. The server keeps the visit of its last show as state of the
  message (ADR 0323), from the visit the SDK names; the browser keeps nothing (ADR 0321). A show the
  site or a route took away does not count.
- **The site puts things off.** `pause()` and `resume()` in the SDK hold every overlay and `bar`,
  forms and Displays alike, on the page view; a pause takes away what is already on screen. The site
  decides where an `embedded` Display may go by the Placements it puts on a page. No stop list of
  URLs. What a site renders itself is decided in getsphericon/sphericon#3046.
- **A route re-checks.** On each navigation, a single-page one included, the SDK checks the Page
  rules again; a Display that no longer matches is taken away. Neither a pause nor a route is a
  close: the Display returns on the next page that matches.
- **A phone gets no modal.** On a phone a `popup` Display shows as a `slide-in` at the bottom.
- **Only the close button and Escape close.** A click outside a `popup` closes nothing, since a close
  ends the Display for good (ADR 0322). The SDK does the rest, and the author cannot turn it off: a
  `popup` is a modal dialog (focus moves in, Tab stays inside, focus returns to where it was before
  the Display opened, else to the start of the page); a `slide-in`, a `bar` and an `embedded`
  Display take no focus, are announced as a status and close by keyboard, Escape too while focus is
  inside; with reduced motion nothing animates; a `bar` lies over the content, shifting no layout,
  and never covers the focused element.

## Considered options

- **Two Formats, `bar` and `embedded`.** Safer, but an offer that should interrupt would go to an
  On-site form, which cannot address a Contact or end at the purchase.
- **A Display's own overlay, apart from forms'.** A capture popup and an offer would open together.
- **Forms before Displays on a tie, or a random tie.** The message a marketer sent to one person
  would lose to a form shown to everyone.
- **A higher priority replaces what is visible.** No product does; a person reading a message would
  see it swapped.
- **A visible Display survives the route, as Customer.io's.** An offer would sit over the payment
  form.
- **An overlay on every page view until it is done with.** A slide-in ignored on one page returns on
  every click and keeps every other overlay off the page.
- **Count shows in Web Storage.** A browser keeps nothing of a Site message (ADR 0321), and a count
  there would not follow the person to the phone.
- **A click outside closes, as Braze and Iterable default.** A stray tap would end an offer for good.
- **A Teaser on a phone, as a form's popup has.** A new part of every Site message's content for one
  device.
- **Spacing set by the Workspace.** A setting with no need the cases found.

## Consequences

- ADR 0092's Form priority is the On-site priority, and its one overlay per page view counts Displays.
- The `site` Message content gains the Format, the Placement, the Page rules, the triggers and the
  On-site priority; the SDK gains `pause()`, `resume()` and a re-check on navigation, and the
  personal read names the visit.
- The form editor's "Form priority" field is renamed On-site priority when Displays are built.
- Taking a visible Display away on a route that no longer matches and refusing a close on a click
  outside go beyond what the products found do.
