---
build: [3058, 3069, 3070, 3071, 3072, 4448, 4454]
---

# On-site form figures are kept in a daily rollup, and a form takes no attribution

An On-site form records `onsite_form.shown`, `.closed`, `.submitted` and `.clicked` on the Visitor and its
Contact, naming the form, its version and the device (ADR 0086). Counting them on every read of a form's page or
of the forms list is slow, so the figures need rows of their own. Revenue is credited to the Broadcast or
Automation of a Contact's last human click on any Channel (ADR 0083). Decided in the reporting ticket
(getsphericon/sphericon#959); the maintainer asked for best practice.

## Decisions

- **Figures, as the form tools report them:** views (`shown`), submits, submit rate (submits / views, as Klaviyo
  and OptinMonster count it), closes, clicks on a URL button, new Contacts the form created, Confirmations it
  brought per Channel (email double opt-in, an SMS START carrying its token). Per day in the Workspace time zone
  (ADR 0057), split by device. Unique visitors are not counted. A form shown on purpose (the URL parameter or a
  draft preview, ADR 0089) records nothing.
- **A daily rollup keeps them.** One row per form, version, day and device holds the counters, added to as the
  Events are recorded, and lives as long as the form. It also counts the submits a bot check caught, as `spam`
  and apart from the submits
  ([[0315-a-form-submit-that-fails-a-bot-check-is-answered-with-success-and-recorded-as-spam]]).
- **A figure counts on the day the visitor acted.** A view, a close or a click takes the day of its age when it
  arrives, so a late one does not fall on the wrong day
  ([[0360-a-form-observation-is-dated-by-its-age-and-names-a-form-step]]). A Confirmation counts on the day its
  form was filled in, in that day's version and device: a day's Confirmations then compare with that day's
  submits, and a past day may still grow while they arrive
  ([[0326-form-figures-identify-receipts-and-an-archived-segment-at-publish]]).
- **A change of the Workspace's time zone is not re-counted** (ADR 0326): the day of the change mixes the two
  zones, and every day before and after it is whole.
- **A form takes no attribution.** It is not a send, so Attributed revenue stays the messages'
  (ADR 0083). A form has its own figure, **Captured revenue**. Each Order counts once for that
  form, on the day, version and device of the Contact's last Form submit before the Order, if within
  the current Attribution window. The Contact may be new or known. The report reads net revenue in
  the Reporting currency each time (ADR 0064, ADR 0405), so a refund, cancellation, late Order or
  changed window can revise a past day. Two forms and a message may each count that Order. Captured
  revenue is labelled apart from Attributed revenue and is absent on banners.
- **Per version:** the form's page filters the figures by version, all versions by default, so an
  author sees what a change did.
- **Where:** the form's page shows totals, a daily chart and the device and version splits; the
  forms list shows views, submit rate and new Contacts. The Overview gains nothing.
- **A step funnel is a rollup of its own.** A `reached` observation counts a Form step per form, version, day
  and device beside the daily figures, which would otherwise be split by a step they do not have (ADR 0360). It
  records no Event and touches no Contact
  ([[0313-an-on-site-form-branches-on-questions-and-the-server-picks-its-form-result]]).
