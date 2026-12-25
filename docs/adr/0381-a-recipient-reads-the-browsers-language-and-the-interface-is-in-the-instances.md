---
status: accepted
build: [3821, 3886, 3887]
---

# A recipient reads the browser's language, and the interface is in the Instance's

> Amends [[0121-a-preference-page-per-destination-and-only-the-person-lifts-a-refusal]] (the language of the
> Preference page), [[0255-the-author-writes-the-footer-and-the-system-supplies-what-it-lacks]] (the language of the
> lines the system supplies) and [[0013-double-opt-in-confirmation]] (what the Workspace writes in the confirmation
> email). Keeps the rule of
> [[0096-a-user-regional-format-is-a-locale-for-display-never-a-pattern-or-a-workspace-default]] that the language of
> the UI is the Instance's.

## Context

One language, the Instance's, covered both the console and everything the app says to a recipient, and English was
the only one. A recipient of a Russian email who followed its unsubscribe link landed on an English page. ADR 0121
and ADR 0255 left this for the app's second language.

## Decisions

- **The language of the interface decides nothing that a recipient reads.** `SPHERICON_APP_LOCALE` is the language
  of the console, the Staff console, mail to Users and the errors of a form, one for the whole Instance and read at
  start: `en`, `ru` or `es`.
- **What a person opens in a browser is in the browser's language**: the Preference page, the confirmation page and
  the fixed phrases of an On-site form, in the same three languages, and in English for any other. The message with
  a fresh preference link is in the language of the page it was asked for on.
- **What is sent, the author writes.** The Workspace also writes the button and the closing line of the confirmation
  email, beside its subject and introduction. The app's own starting texts are in English on every Instance: the
  default footer, the starter Templates, the defaults of the confirmation email and the unsubscribe line the system
  supplies when a message has none.
- **An email declares no language.** The app does not know the one it is written in.
- **The external API and MCP answer in English on every Instance**: their readers are programs and agents.
- **A new string lands in all three languages.** A catalog that lacks one fails the checks.

## Considered options

- **A language on the Workspace** for all it says to recipients. The author already writes the messages in their
  own language, and the pages have the browser to ask, so the setting would repeat what is known.
- **The Contact locale** for the pages. A test link and an address no Contact holds have none, and it is mostly
  filled from the browser (ADR 0072).
- **The Instance's language for recipients too**, as before. Whoever runs the Instance would choose the
  language of every Workspace's recipients.
- **A language of the interface per User.** Every server text would have to know its reader. One language per
  Instance needs only the catalogs.
- **Letting translations lag behind English.** The interface would drift into a mix of languages.

## Consequences

- A person whose browser is in English reads an English page after an email in another language.
- A Workspace that never sets its footer or its confirmation email sends them in English.
- A change that adds a string carries its translations, an outside contributor's too.
- The labels of a Provider's settings come from its manifest and stay in English.
