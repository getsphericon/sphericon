# A deleted Integration or Sending domain is never restored

The app discarded an Integration and a Sending domain and named the state `archived` in the
contract, with an `archived` list filter and an `unarchive` operation, and ADR 0066 then gave the app
a view of the archived ones to restore them, as for a Broadcast or an Automation. Unlike those, a
provider or a domain is not work a person comes back to: an archived one is a credential or a DNS
setup nobody sends with. The view added a place to look and a second state to reason about, and
restoring a domain had its own refusal (the same domain added again meanwhile).

## Decisions

- **Deletion is final.** On `/site` and `/api` an Integration and a Sending domain have a `DELETE`
  operation (204), refused with 409 while live work uses them, as archiving was. There is no
  `unarchive`, no `archived` list filter and no view of the deleted ones in the app. The app confirms
  with the typed name: the deletion cannot be undone.
- **The row is still discarded, not removed** (ADR 0049). History needs it: the Outbound messages,
  reports and the reputation figures it took part in, the Automation version that names it, and the
  provider callbacks its hook still reads. A by-id `get` still answers for a deleted row, with
  `discardedAt` set, so what names it can show its name. It is read-only
  ([[0100-archive-is-not-discard]]).

## Consequences

ADR 0066's gap "restoring an archived Integration or Sending
domain" is closed by removing the capability, not by a screen. The Audit log still records the
deletion as `integration.discard` and `sending_domain.discard`.
