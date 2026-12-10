---
status: accepted
build: [2358, 2359, 2360, 2361, 2362]
---

# Sign-up shows when verification mail can be requested again

> **Amended by [[0229-a-failed-verification-mail-is-requested-again-never-recovered]]:** a failed verification mail is never recovered by an operator; the
> person requests another link. Its "Recovering verification mail" section no longer applies.

When Sign-up requires email verification, submitting the form and asking for another verification
link share one limit per email address across browsers. Someone waiting for mail should know
when another request will be accepted, even after refreshing the page or switching devices.

## Requests and waiting time

The server allows one request per minute and, by default, three requests before a one-hour wait.
The hour starts with the last accepted request. For example, requests accepted at 14:00, 14:01
and 14:02 make 15:02 the next available time. The server applies the configured address limit
and supplies the next available time with each accepted request, including the last available slot.

A request during either wait gets HTTP `429` with `Retry-After`. Check the limit before creating a
User or changing an existing registration. A refused request consumes no slot, leaves the deadline
in place and preserves the password, the Sign-up browser binding and any valid verification link.

New, Unverified and Verified addresses all spend the same slots and get the same response for the
same request history. Publishing the wait lets another person infer recent requests for an address.
We accept that disclosure so the person can see when to retry from any browser. Whether the
address belongs to a User stays private. This amends the Sign-up behavior in
[[0031-no-endpoint-confirms-an-address-is-taken]]. Password recovery keeps its separate counter and
its silent per-address `202` under [[0025-rate-limiting-hybrid-store-workspace-key]]. When the
Instance does not require email verification, a resend keeps its silent per-address budget and
returns no request schedule.

## What the person sees

On acceptance, show **Check your email** and “Request accepted for {email}. When the email arrives,
open the link in this browser.” Offer **Edit email address** and **Sign in**. Acceptance acknowledges
the request; delivery can still fail. Disable the resend button while a request is in flight and
until the server's deadline. Show a countdown for the minute wait and the local time for the longer
wait. A refusal shows the same next available time.

## Recovering verification mail

The queue retries temporary delivery failures automatically. A missing System sender or a
configuration refusal raises the `SphericonVerificationMailSenderConfiguration` alert. The queue
holds the original Notice for recovery through the 30-day failed-job retention window. After
repairing the sender, the operator runs `sphericon verification-mail recover` to requeue the latest
applicable verification email per affected address and print one JSON outcome per affected Notice.
Recovery spends no user request slot.

Before retrying, check that the User still needs verification at that address and that the link
is still valid for the current registration. A newer applicable request supersedes the original
even while its Notice is waiting to be issued. Skip superseded or expired links, already verified
addresses and permanent recipient failures, and show the operator why each was skipped. An expired
link requires a fresh request from the person's browser.
