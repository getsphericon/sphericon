---
build: [2358, 2359, 2360, 2361, 2362]
---

# Sign-up shows when verification mail can be requested again

When Sign-up requires email verification, submitting the form and asking for another verification
link share one limit per email address across browsers. Someone waiting for mail should know
when another request will be accepted, even after refreshing the page or switching devices.

## Requests and waiting time

The server allows one request per minute and, by default, three requests before a one-hour wait.
The hour starts with the last accepted request. For example, requests accepted at 14:00, 14:01
and 14:02 make 15:02 the next available time. The server applies the address limit
and supplies the next available time with each accepted request, including the last available slot.

A request during either wait gets HTTP `429` with `Retry-After`. Check the limit before creating a
User or changing an existing registration. A refused request consumes no slot, leaves the deadline
in place and preserves the password and any valid verification link. A request of the link binds no browser:
any link that works may be opened in any Sign-up browser
([[0358-a-sign-up-browser-stands-for-the-password-entered-in-it]]).

New, Unverified and Verified addresses all spend the same slots and get the same response for the same request
history. Publishing the wait lets another person infer recent requests for an address. We accept that disclosure
so the person can see when to retry from any browser. Whether the address belongs to a User stays private
([[0031-no-endpoint-confirms-an-address-is-taken]]). Password recovery keeps its separate counter and its silent
per-address `202` under [[0025-rate-limiting-hybrid-store-workspace-key]]. When the Instance does not require
email verification, a resend keeps its silent per-address budget and returns no request schedule.

## What the person sees

On acceptance, show **Check your email** and “Request accepted for {email}. When the email arrives,
open the link in this browser.” Offer **Edit email address** and **Sign in**. Acceptance acknowledges
the request; delivery can still fail. Disable the resend button while a request is in flight and
until the server's deadline. Show a countdown for the minute wait and the local time for the longer
wait. A refusal shows the same next available time.

## When the mail fails

The queue retries a temporary failure until the one-minute wait before the next request ends. After that, or on a
permanent failure, nothing sends that Notice later: the person asks for another link. A missing System sender
or a configuration refusal raises the `SphericonVerificationMailSenderConfiguration` alert, and links requested
after the repair go out ([[0229-a-failed-verification-mail-is-requested-again-never-recovered]]).

## Considered options

- **Keep the failed Notice for 30 days and let an operator recover it with a command.** We did this and dropped it:
  it made the queue the store of the Notice's state, and the person waiting for the mail already has the remedy.
