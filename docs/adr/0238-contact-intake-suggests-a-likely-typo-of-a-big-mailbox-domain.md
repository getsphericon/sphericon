---
status: accepted
build: [2495, 2496, 2497, 2498, 3062]
---

# Contact intake suggests a likely typo of a big mailbox domain

> Amends [[0117-contact-intake-refuses-a-new-address-at-a-domain-without-mail]]: every intake path also
> checks an address for a likely typo of its domain, and the check is a warning on all of them.

A person who types `jane@gmial.com` into a sign-up form never gets the Confirmation and never learns
why, and a Workspace whose list holds such addresses mails nobody at them. ADR 0117 catches a typo
only when the misspelt domain has no mail, and only on the batch intake. A misspelt domain can
resolve and belong to someone else, and a form's address is not checked at all. The cheapest fix is
the one sign-up forms commonly use: say "Did you mean `jane@gmail.com`?" while the person is still
there.

## Decision

- **A typo is a warning, never a correction and never a refusal.** A misspelt-looking domain may be a
  real one, and a correction made by the app could mail a stranger. The address is kept as typed
  unless the person or the Member changes it.
- **Every intake checks it**, unlike ADR 0117's domain check: the Form host and the embedded form, a
  Member adding a Contact in the console, a CSV import's preview and run, and the external contacts
  batch. The check needs no network, so it costs nothing where the DNS check would.
- **The result names the suggestion.** A batch item and a previewed row carry the warning
  `email_typo` beside `disposable_email` and `role_email`, with the suggested address in a field of
  its own. The console shows it next to the address with a one-click fix.
- **A form asks once.** A form submission whose address looks like a typo is answered with the
  suggestion and stores nothing. The form runtime shows "Did you mean …?"; the person takes the
  suggestion, or sends the same address again, which the runtime marks as meant as typed and the
  intake then accepts.

## How

- The suggestion is the one `github.com/AfterShip/email-verifier`'s `SuggestDomain` gives: the closest
  of its free mailbox domains by Levenshtein distance, then the closest known second-level and
  top-level parts, nothing when the domain is already a known pair.
- The binary still does not link the library (`tools/addresslistgen`). The generator writes the
  library's suggestion lists into `internal/kernel/addresscheck/lists_gen.go` beside the disposable
  and role lists, `addresscheck` ports the short function over them, and the generator checks that the
  port answers as the library does for every listed domain.

## Consequences

- The suggestion lists age with the library's release, as the disposable list does.
- A domain close to a big provider's but real (a company's own) draws the warning on every import of
  it. The warning stores the row, so the cost is a look, not a lost Contact.
- A form takes a second submission for a real address that looks like a typo; it never refuses one.
