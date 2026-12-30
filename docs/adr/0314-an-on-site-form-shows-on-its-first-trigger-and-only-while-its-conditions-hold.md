---
build: [3269]
---

# An On-site form shows on its first trigger, and only while its conditions hold

An On-site form shows by its Display rules
([[0089-display-rules-the-browser-decides-when-the-server-decides-whom]]). Their triggers were first combined
with AND, so "after ten seconds or on exit intent" took two forms, and on a phone, where exit intent never
fires, a form that asked for it never showed. Popup tools show a form on the first trigger that fires, and
survey tools keep a trigger (the moment) apart from the conditions that must hold.

## Decisions

- **Triggers are combined with OR:** a delay, a scroll depth, exit intent on a desktop and an Event the tracker
  records on the page. The first that fires shows the form. A Display in a popup or a slide-in takes the same
  triggers ([[0328-a-display-shares-the-page-with-on-site-forms-by-one-priority]]).
- **Conditions are combined with AND:** the Page rules (the URL and the device, which a Display has too), pages
  seen in the visit, new or returning Visitor, the UTM and referrer the visit began with, the audience and the
  schedule. A trigger shows the form only while they all hold.
- **By hand stays exclusive.** A form shown on a click or by a call from the site's code ignores the
  other triggers, as before.
- The browser decides when and where, the server decides whom.
