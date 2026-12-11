---
status: accepted
build: [2455, 2456, 2457, 2458]
---

# A send starts only from a verified Sending domain

> Amends [[0010-sending-domains-native-dkim]]: the send gate is also asked when a send starts, and
> its hold is left to a domain that loses its verification after the start.

An email Integration is saved with any From, and a Broadcast saved with no From of its own sends
from the Integration's. Nothing checked that From before the send: a Workspace that connected its
provider, added its Contacts and finished the Setup checklist ([[0227-the-setup-checklist-covers-basic-workspace-setup]])
could schedule a Broadcast that was held at its send time for `unverified_domain`. The Broadcast
form even told it that the Integration's From would be used until a domain was verified.

## Decision

- **An email Integration may be saved with a From on no verified Sending domain.** The settings
  are set up in their order, the provider first and the domain after
  ([[0220-the-settings-sidebar-is-flat-and-ordered-by-first-setup]]).
- **A send does not start without one.** Sending or scheduling a Broadcast, publishing a Broadcast
  series and publishing an Automation are refused, like a Transactional request already is, while
  the From they would send from (their own, else the Integration's; an Automation's send step has
  none of its own) is on no verified Sending domain. A Broadcast's refusal is the From save check's
  own, on its From field, where the verified Sending domains are offered; its review, read before
  the confirmation opens, refuses it too. An Automation's, which has no From field, has a problem
  code of its own and leads to Domains; it comes at Publish, like the postal address's. The start
  asks the send's own gate, without sending, so the two cannot drift.
- **Send now arms a Broadcast as Schedule does.** It refuses what Schedule refuses: no postal
  address, a Send route that cannot send, a From on no verified Sending domain, content its Channel
  cannot send. A Send route that cannot send was held after Send now; it is refused before it, as
  at Schedule.
- **A test send keeps [[0041-test-send-falls-back-to-the-system-sender]].** With no verified Sending
  domain the System sender sends it to the asker; otherwise it is already refused at once.
- **The `unverified_domain` hold stays** for a send that started from a verified domain that then
  lost its verification, or whose Integration's From was changed to another domain afterwards:
  saving an Integration is not a start, and it is not refused. Its Needs attention item leads to
  Domains.
- **No new state.** No Needs attention item and no state on the Integration say that its From is
  not verified; the refusal at the start is where a Workspace learns it. The Test inbox still takes
  any From and marks it.

## Considered options

- **Refuse the Integration's save, like the confirmation email's From**: rejected, it turns the
  setup order around. The confirmation email is sent the moment a Contact signs up, so it has no
  start to refuse at.
- **Hold at send time only (as before)**: rejected, the Workspace learns of the domain only after
  it scheduled the send, from a held Broadcast.
- **A Needs attention item or an Integration state for an unverified From**: rejected, one more
  state to keep for what the refusal at the start already tells.
