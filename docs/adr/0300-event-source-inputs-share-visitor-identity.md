---
status: accepted
build: [3059, 3073, 3074, 3075, 3076, 3077, 3078, 3079, 3080, 3081, 3082]
terms: [Event source input]
---

# Event source inputs share Visitor identity

A website reports a visit through Segment. A backend later identifies the same visitor through
Segment. Splitting the two feeds into separate Event sources would lose the link between the
visit and the Contact. Trusting the entire platform would give the browser the backend's authority
to change that Contact. This amends ADRs 0073, 0100, 0164, 0236, 0258, 0260, 0265, 0295 and 0297.

## One source, independently authorized inputs

Keep one Event source per platform in a Workspace. On first connection, create an input named
`Default` and issue its Key without requiring a name. Users can rename it and add other inputs
such as Website and Backend. Each has independent access, trust and activity. The Key identifies
the input. The source keeps its Visitors and history even when all inputs are disconnected.
Archive an input to remove it from active use and revoke all its Keys. Unarchive restores
the same input with its history. Issue a fresh Key before receiving data again. Only deleting
the Workspace removes the input permanently. The Event source itself stays as in ADR 0236.

Apply the server-only declaration to the authenticated input. A forwarded Identify is a claim
by default. Reserve the server-only declaration for inputs that receive exclusively server-side calls.
The rules for proving identity, declaring Custom fields and replacing addresses follow
that declaration. A catalog destination alone gives no extra authority. Switching to
server-only revokes all previous Keys immediately and issues a new Key. This prevents a
previously configured sender from gaining authority through a Key it already holds.
Lowering trust takes effect at once and keeps the Keys.

Share the platform's Visitor namespace across inputs. Recognize retries of Track and Identify
within each input, keeping the separate operations and retention rules of ADR 0295. Otherwise a
browser Identify could consume the message ID of a proven Identify on Backend. Two inputs can
therefore record the same event twice. When changing from a manual webhook to a catalog
destination, keep the same input and forward the original message ID. Key rotation and renaming
preserve this history. The rules for Backfill and financial identity remain in force.

## Setup and access

List the platform once in Data sources. When a ready-made destination and a manual webhook
share a payload and authorization scheme, offer two setup guides for the same input. Keep
the choice out of stored configuration when it changes only the instructions. The user can
move between the guides without replacing credentials or starting a second history.

Give each Data source an Authentication section. Explain the method and where to obtain the
credential before setup. For an Event source input show the endpoint, bearer header format,
Key state, prefix, issue date, last use and controls to rotate or revoke the Key. Show the
secret once. Where a Connection authorizes an account, show its authorization and permissions.
Where a provider signs callbacks, explain what is verified. Keep store imports and business
callbacks on their Connection under ADR 0294.

For arbitrary payloads, leave field mapping to the sending application or a workflow in
Zapier, Make or n8n. Send the mapped data through the HTTP API with a scoped API token
as in ADR 0294. A setup guide alone provides no evidence that a particular workflow is
connected (ADR 0297). Defer a generic incoming webhook and mapping editor.

## Membership and credentials

Use the existing fixed Workspace Roles and permission checks of ADR 0061. Every Member can
see sources, inputs, setup instructions, status and activity. Require `event_sources:manage`
to manage inputs, change trust, enable or disable intake and issue, rotate or revoke Keys.
Owners and Admins hold this Permission in the core. Keep configurable roles and granular
access policies in Enterprise Edition under ADR 0014.

- Rotate for a planned replacement. The new Key works immediately with no scheduled expiry.
  Its predecessor remains valid for 24 hours unless retired sooner. Show last use for each Key. Finish
  the rotation by retiring the predecessor early or waiting for it to expire. Refuse a
  second rotation while both Keys are valid.
- Revoke access to invalidate every Key of the input immediately, including both during a
  rotation. Other inputs keep working.
- Disable an input to refuse delivery with 403 while preserving its credentials and settings.
  Warn that the platform may discard refused messages. Keep no queue for these deliveries.
  Enable resumes intake with still valid credentials. Keep 401 for an invalid Key and 503
  for temporary unavailability.

## Access and activity are independent

Issuing a Key establishes access. Show that the input is waiting for events until data arrives.
Report use of a particular Key separately from the input's delivery history. A previous Key's
traffic cannot verify a replacement. Show activity and diagnostics for each input so a working
website feed cannot conceal a backend feed that has never delivered.

Test authentication checks the Key and receiver availability without writing customer data.
Test delivery has a separate URL using the same Key and adapter. Show how the sample was
received and parsed in diagnostics. A ready-made destination uses this URL for its test
action where supported. A sample sent to the ordinary URL is an ordinary delivery.
Neither test creates Contacts, records Events, consumes live message IDs, starts Automations
or counts as live activity.

Evaluate silence per input. Needs attention names the affected input even if another is busy.
Keep the existing window of 24 hours through seven days since the last delivery, including
Backfill. Exclude archived or disabled inputs, inputs without a valid Key and inputs that never delivered.
Keep the affected Automation grouping of ADR 0164 at input level.
