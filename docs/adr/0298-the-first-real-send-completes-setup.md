---
build: [2995, 3026]
---

# The first real send completes setup

An email sender with an unverified domain and a Contact with only a phone number could finish the old checklist, which asked
for an Integration and a Contact. Contacts can arrive through Events, forms, sync or the API, so requiring an import would add
work even for a Workspace already sending successfully.

## The checklist

- **Two steps, Set up sending and Send your first message**, for any real Channel. Contact creation, import and audience size are
  no step and no condition. Drafting and other work are allowed while setup is pending.
- **Setup is complete for good as soon as a real Broadcast, Automation or Transactional message is Sent on any Channel**, even if a
  step still looks incomplete. Sent means the Provider accepted the message. A queued request, a refusal, a Test send or a
  capture by the Test inbox never counts. Waiting for delivery would exclude Channels without delivery reports.
- **Onboarding never restarts.** A later failure goes to Needs attention with a direct repair action.
- **A Member may dismiss the checklist** for themself alone.

## Setting up a sender

- **A modal picks a Provider, and a page sets it up.** As a modal, the setup scrolled inside the dialog, and a person who left to
  publish DNS records had no address to come back to. The same page is reached from the Overview, Sending providers, a
  Broadcast and an Automation. With accounts there already, it first offers to add a sender to one of them.
- **The account and its first sender are one form in two steps, created in one request.** A refusal saves nothing, so there is no
  half-saved account and no setup to resume.
- **What cannot finish at once is a To-do step on the account's page**, in any order: the Sending domain, delivery notices, business
  details. The steps are derived from the saved resources and no setup state is stored. A sender may be saved before its
  domain is verified. An open step is an ordinary state of the account.
- **Delivery notices are set up automatically where the Provider supports it.** Otherwise there are instructions, and skipping them
  leaves a visible warning about missing feedback (ADR 0232).
- **A save checks the account's access**, on every API. Refused credentials are not saved. When the Provider does not answer or
  offers no check, the save goes through and the account's page says its access is not confirmed.
- **A field that is optional or has a default is under Advanced settings**, by that rule and not by a list per Provider.
- **The page says whether marketing and Transactional email are ready**, each on its own line, and does not ask which is meant.
- **A Broadcast and an Automation show the sender's status and a plain link to its account.**

What the page asks of a particular Provider comes from the Provider's manifest (ADR 0319).

## Considered options

- **A checklist that follows a Workspace through its first email**, and then one of an Integration and a Contact. We did both and
  dropped them: the first left Workspaces that use SMS or Telegram with email steps, the second could finish with nothing that
  can send.
- **The whole setup in a modal with fewer fields.** DNS still takes hours, and a dialog has no address.
- **A wizard with a screen per step.** DNS would block the steps that do not depend on it.
- **A review step before the save.** It repeated what was typed and hid the password, so it caught no mistake.
- **Saving the account first and its sender after it**, with a typed result that says which of the two was saved,
  and an outcome of each submission kept for 24 hours under an ID in the browser's tab, so that a lost reply could
  be recovered. We did this and dropped it: one request that saves both or nothing leaves nothing to recover.
- **Save the draft and come back.** It saves a draft the author did not ask to save.
