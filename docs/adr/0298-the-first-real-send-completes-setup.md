---
status: accepted
build: [2995]
---

# The first real send completes setup

> **Amended by [[0319-the-app-has-no-code-for-a-particular-provider]]:** setup is created in one go and has no resumable flow, no Continue
> setup and no step that is saved and continued. What cannot finish at once stays a To-do step on
> the account's page.

An email sender with an unverified domain and a Contact with only a phone number could finish
the old checklist. Contacts can arrive through Events, forms, sync or the API. Requiring an
import would add work even for a Workspace already sending successfully. This supersedes
ADR 0227 and amends ADR 0073's completion rule.

## Overview

Show two steps, **Set up sending** and **Send your first message**. Show progress for any
real Channel. Allow drafting and other work while setup is pending. Contact creation, import
and audience size have no checklist step or completion condition. Check actual recipient
eligibility for the send.

Complete setup permanently for the Workspace as soon as a real Broadcast, Automation or
Transactional message is Sent on any Channel, even if a setup step still looks incomplete.
Sent means the Provider accepted the message. A queued request, refusal, Test send (including
the System sender), or Test inbox capture never counts. Waiting for delivery would exclude
Channels without delivery reports. A Member may dismiss the checklist independently of others.
Later failures go to Needs attention with a direct repair action. Never restart onboarding.

## One form creates the account and its first sender

Use the same form from Overview, Sending providers (ADR 0297), a Broadcast or an Automation.
Show Providers grouped by Channel without a separate Channel selection screen. Respect the
originating Channel when known. The form creates the account and its first sender in one go
(ADR 0299), and the user returns to the originating task. What cannot finish at once, the steps
2 to 4 below, are To-do steps on the account's page and in its "needs attention" status: an
ordinary state of the account, not a setup to continue. Overview links to that page.

1. Authorize or reuse an account and configure the sender together. For email collect From
   name and address. Keep the first real default rule and allow several senders per account.
   In a Broadcast choose the sender with its route, retaining an advanced From override.
2. Derive the suggested Sending domain from From, reuse verification or show the DNS records
   and verification there. Allow saving before verification. Derive readiness from current
   checks without storing another Integration status. Keep ADR 0233's check on the actual From.
3. Set up delivery notifications automatically when supported. Otherwise show instructions
   and allow skipping with a visible warning about missing feedback (ADR 0232).
4. Collect missing business details inline. For marketing email require the postal address and
   any applicable Consent statement under ADRs 0156 and 0268. Keep each message type's own
   requirements. A custom Tracking domain is optional.

Show readiness for the applicable use, including a working authorization and sender and, for
external email, a verified Sending domain. Offer an optional test through that sender once
ready. A preview sent earlier via ADR 0041's fallback cannot validate the configured route.
