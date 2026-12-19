---
status: accepted
build: [3026]
---

# Sending setup has a page of its own

> Amended by [[0306-retrying-sender-setup-keeps-the-saved-account]]. A submission
> records its outcome for retries. The account page still derives the remaining setup
> from the saved resources.

> **Amended by [[0319-the-app-has-no-code-for-a-particular-provider]]:** Add account is one form in two steps and creates the Connection and its
> first sender together, so there is no half-saved account and no Continue setup. A Provider's
> page, an account's page and a sender's modal are those of ADR 0297. Setup steps that cannot
> finish at once are To-do steps of the account's page, derived from the saved resources; the
> page's status is "needs attention" while one is open. A Broadcast's editor shows the sender's
> status and a plain link to its account, and no longer opens setup in a new tab.

ADR 0298 asks for one resumable setup flow and names no container for it. Built as a modal, it holds an
account form, a review, a sender form, DNS records, delivery notices and business details: the form
scrolls inside the dialog, and a person who leaves to publish DNS has no address to come back to. This
amends ADRs 0292 and 0298.

## A modal picks, a page sets up

- The modal chooses a Provider and nothing else. Its tabs are Email, SMS and Messengers. Messengers
  groups Channels (Telegram, later WhatsApp) and is not a Channel.
- Choosing a Provider opens its page. With Connections to it already, the page first offers to add a
  sender to one of them. Another account is a second choice. A Telegram bot owns one webhook
  (ADR 0292), so its page offers a new bot and links to the bots already connected by username.
- The account and its first sender are one form in two steps, a Mantine Stepper: step 1 is the
  access, the account's schema; step 2 is the first sender, the use schema. Next only checks the
  fields against the schema in the browser. The Connection and its first sender are created in one
  request. A refused authorization comes back at its field path (`/authorization/...`) and the
  Stepper returns to step 1. A sender picked from the Provider's own list is looked up in step 2
  with the access of step 1; the lookup saves nothing.
- A field that is optional or has a default is under Advanced settings, by that rule and not by a list
  per Provider. The account's name is there too, filled in from the Provider's. For Telegram the
  account and its only sender share one visible name at creation so people can distinguish bots
  before saving. The bot's page separates renaming the account from replacing its token.
- Every Connection has a page: its senders and what is left to do (Sending domain, delivery notices,
  business details), in any order. No setup state is stored.
- The page says whether marketing and Transactional email are ready, each on its line, and asks nothing
  about the intended use.
- The Test inbox has a page too. It says what the inbox is, when a message goes there and where to read it.
- A Broadcast and an Automation show the sender's status and a plain link to its account.

## A save checks the account

ADR 0292 listed a review step before a save. It repeated what was typed and hid the password, so it
caught no mistake. The server now checks access when an account's credentials are saved, on every API.
Refused credentials are not saved. When the Provider does not answer or offers no check, the save goes
through and the account's page says its access is not confirmed.

## Considered

- **Keep the modal with fewer fields.** DNS still takes hours, and a dialog has no address.
- **A wizard with a screen per step.** DNS would block the steps that do not depend on it.
- **Save the draft and come back.** It saves a draft the author did not ask to save.
