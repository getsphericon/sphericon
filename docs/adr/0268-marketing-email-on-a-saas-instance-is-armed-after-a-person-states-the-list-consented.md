---
build: [2829, 2830]
---

# Marketing email on a `saas` Instance is armed after a person states the list consented

## Context

Marketing email goes only to a Verified address by default
([[0428-marketing-email-goes-only-to-a-verified-address]]), and that says nothing about consent: a person who
proved an address may never have agreed to marketing. Spamhaus asks a sending platform for confirmed opt-in as a
minimum, and a list mailed unconfirmed cannot be made confirmed afterwards. But a Confirmation is asked of only
some Contacts (ADR 0013), since an import records one only where a row carries evidence, and requiring it of
every Contact would leave a list brought from an earlier system unmailable.

So nobody would ever say where the list came from. The postal address already has the shape such a
statement needs: the sending of marketing email is refused until a person has given it (ADR 0156).

## Decisions

- **A Consent statement is asked once per Workspace.** An Owner or Admin states in the console that the
  people the Workspace mails agreed to receive its marketing. The Workspace keeps who stated it and when,
  in every install, and the Audit log has an entry.
- **Arming marketing email needs it**: Schedule and Send of an email Broadcast, and Publish and Activate
  of an Automation with an email send Step, are refused with 409 `consent_statement_required`, where
  ADR 0156 checks the postal address. The audience is not counted: the question is asked of the
  Workspace, not of one send.
- **Nothing stands for it**: every Workspace is asked, whether or not its marketing email needs a Verified
  address. The statement is in Privacy and consent
  ([[0423-the-menu-keeps-one-place-for-each-thing-and-a-channel-adds-no-entry]]).
- **Only a `saas` Instance asks** (ADR 0060). There the operator answers for senders it does not know; on
  a self-hosted Instance they are usually one organization.
- **Only a person states it.** `/api` and MCP cannot, as they cannot set the postal address: an agent has
  no knowledge of the list to give. `GET /workspace` says whether the statement is still required, so an
  agent sees the gap before it asks for a send. It names no Mode.
- **It creates no Confirmation.** It is a statement about a list, not evidence of one person's consent,
  and a Contact's consent history does not show it.
- **Transactional email, a Test send and the other Channels do not need it.**

## Considered options

- **Requiring a Confirmation of every Contact by default.** It makes a moved list unmailable on day one and
  is turned off for that reason, by people who then have said nothing about consent.
- **Not asking a Workspace that requires confirmed opt-in.** We did this and dropped it with that policy: a
  Verified address says nothing about consent (ADR 0428).
- **Asking at the first send to unconfirmed Contacts.** It needs a count of the audience at each send for
  an answer that does not depend on it.
- **Asking at every import.** A box ticked each time is ticked unread, and Contacts that arrive through
  `/api` would go round it.

## Consequences

- A list imported after the statement is covered by it without a new question.
- The statement does not stop a person who lies. A bad list is caught by its bounces (ADR 0269) and by the
  Abuse detector (ADR 0026); the statement says who answered for it.
