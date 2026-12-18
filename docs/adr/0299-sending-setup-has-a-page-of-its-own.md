---
status: accepted
build: [3026]
---

# Sending setup has a page of its own

> Amended by [[0306-retrying-sender-setup-keeps-the-saved-account]]. A submission
> records its outcome for retries. The account page still derives the remaining setup
> from the saved resources.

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
  A saved bot account without a sender can still finish setup.
- The account and its first sender are one form with one button. A sender picked from the Provider's own
  list appears once the account is checked.
- A field that is optional or has a default is under Advanced settings, by that rule and not by a list
  per Provider. The account's name is there too, filled in from the Provider's. For Telegram the
  account and its only sender share one visible name at creation so people can distinguish bots
  before saving. The bot's page separates renaming the account from replacing its token.
- Every Connection has a page: its senders and what is left to do (Sending domain, delivery notices,
  business details), in any order. Continue setup always leads to it. No setup state is stored.
- The page says whether marketing and Transactional email are ready, each on its line, and asks nothing
  about the intended use.
- The Test inbox has a page too. It says what the inbox is, when a message goes there and where to read it.
- A Broadcast and an Automation open setup in a new tab, so an unsaved draft stays where it is.

## A save checks the account

ADR 0292 listed a review step before a save. It repeated what was typed and hid the password, so it
caught no mistake. The server now checks access when an account's credentials are saved, on every API.
Refused credentials are not saved. When the Provider does not answer or offers no check, the save goes
through and the account's page says its access is not confirmed.

## Considered

- **Keep the modal with fewer fields.** DNS still takes hours, and a dialog has no address.
- **A wizard with a screen per step.** DNS would block the steps that do not depend on it.
- **Save the draft and come back.** It saves a draft the author did not ask to save.
