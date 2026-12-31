# Gmail Postmaster Tools Connection

A Workspace does not connect Gmail Postmaster Tools, and the app shows none of its figures. The customer reads Gmail's spam
rate and compliance status in Postmaster Tools itself. Every email still carries a `Feedback-ID` (ADR 0130), so that Gmail
can break the rate down by Broadcast and Automation there.

## Why this is out of scope

- **Most marketing platforms send the customer to Google.** Klaviyo, Customer.io, HubSpot, Iterable, Kit, Loops and Resend
  do. Of the marketing platforms read, only Braze connects; the others that do are deliverability tools.
- **It asks much of whoever runs an Instance**: a Google Cloud project and an OAuth client. A client left in testing loses
  its grant every seven days, and a public one may need Google's verification.
- **The figures are coarse.** They come a day or more late, for a whole domain, and only above a volume. The rate of one
  `Feedback-ID` also needs a minimum number of spam reports.

It can be built: the API (v2) is generally available, and its scopes are not on Google's restricted list.

Revisit when customers ask to see Gmail's rate beside their own figures. `postmaster.traffic.readonly` alone cannot list the
domains of an account, so the scopes need another look then.

## Prior requests

- #4440: "Spec: a Workspace connects Gmail Postmaster Tools (ADR 0130)"
