---
build: [3058, 3067, 3068, 3269]
---

# Display rules: the browser decides when, the server decides whom

An On-site form (ADR 0085) shows on the customer's site by its Display rules. The vendors read for
the map (getsphericon/sphericon#948) all evaluate triggers in
the browser and select the eligible audience on the server. A Segment's Condition tests one
Contact's fields, Tags and Events on the server (ADR 0029), so an anonymous Visitor is in no
Segment. sphericon has no cart model and no GeoIP. Decided in the display rules ticket
(getsphericon/sphericon#955); the legal targets are the US and the EU.

## Decisions

- **The browser decides when and where; the server decides whom.** The tracker applies the triggers and the page
  rules; the audience is the server's, and the browser learns only which forms it admits
  ([[0090-on-site-forms-load-from-a-host-of-their-own]]).
- **The first trigger that fires shows the form**, as in popup tools. The triggers of a popup, a slide-in and a
  bar are a delay, a scroll depth, exit intent on a desktop (none on a phone: the vendors' substitutes are
  unreliable) and an Event the tracker records on the page (`track('added_to_cart')`); a form with none shows at
  once. A Display in a popup or a slide-in takes the same triggers
  ([[0328-a-display-shares-the-page-with-on-site-forms-by-one-priority]]). Or only by hand: a click on an
  element the author names by a CSS selector, or a call from the site's code, and then no other trigger counts.
  An embedded form has no trigger: it shows where its Placement is, when its conditions hold.
- **The conditions must all hold**: the Page rules, the visit, the audience and the schedule. A trigger is the
  moment, a condition is what must be true at it, as survey tools keep the two apart.
- **On a phone a popup opens from its teaser** by default, as Drip does, since Google ranks pages
  with intrusive interstitials lower; the author may turn it off.
- **Page rules:** URL include and exclude (equals, contains, starts with, `*`), and the device. **The visit:**
  pages seen in it, new or returning Visitor, the UTM parameters and referrer it began with. No geo (it needs a
  licensed GeoIP database, left for later) and no cart rule (no cart model): a cart prompt comes from an Event
  trigger or a call from the site's code, or from a Segment on Events for a known Visitor.
- **The audience** is everyone, anonymous Visitors, known Visitors, in a Segment or not in a Segment; an
  anonymous Visitor is in no Segment. Publish pins the Segment's latest version in the form's version, as
  Schedule does for a Broadcast
  ([[0316-a-segment-keeps-a-version-of-its-condition-for-each-edit-and-every-use-pins-one]]): editing a Segment
  does not change a live form.
- **A schedule** has a start and an end; a date without an offset is read in the Workspace time
  zone (ADR 0087). Outside it the form does not show and stays active.
- **A form can be shown on purpose.** A parameter on the site's URL shows the live version of a
  given form on any page, whatever its rules, so a carrier's 10DLC reviewer can see an SMS opt-in;
  the form is public anyway. A signed, expiring link from the app shows a draft on the live site.
  Neither records an Event. The parameter is a contract customer sites carry (ADR 0036).

## Considered options

- **Triggers combined with AND.** We did this and dropped it: "after ten seconds or on exit intent" took two
  forms, and on a phone, where exit intent never fires, a form that asked for it never showed.
- **A copy of the Segment's Condition in the form's version.** We did this and dropped it: a copy can drift
  from its Segment (ADR 0316).
