---
build: [2684, 2705, 2706, 2707, 2708, 2709]
---

# A Test send and the Preview show the real mail

## Context

An email Test send ([[0041-test-send-falls-back-to-the-system-sender]]) showed the author a mail without the
footer's unsubscribe link, and Preview ([[0218-an-email-is-written-in-blocknote-and-rendered-to-html-in-go]])
showed the document alone. The author then saw something other than what recipients get: the footer (with the
system's fallback, ADR 0255), the `List-Unsubscribe` headers, the wrapped links and the open pixel. The risk of
sending the real thing is that its links are live: a click or an unsubscribe from a test would be recorded.

## Decision

- **An email Test send of a Broadcast is rendered as the marketing send**: the footer, including the
  system's fallback lines, `List-Unsubscribe`, the wrapped links and the pixel. **Every token is
  inert**: there is no Outbound message, a click redirects and records nothing, and the unsubscribe
  link records nothing and its page says it was a test.
- **The editor's Preview renders the same way**, with sample data.
- **A Test send's result names the sender that made it**, the System sender or the Integration, so
  the editor explains the System sender's From (ADR 0041) only when it was used, and not on a send
  through the Workspace's own Integration.
- A Test send still skips Send-eligibility and leaves no Outbound message or Event.
- **On `site` a Test send is a real message**, stored for one Contact the author picks, and it ends after an
  hour ([[0371-a-site-message-is-plain-text-with-one-link-and-its-test-send-lives-for-an-hour]]).

## Considered options

- **A plain Test send** (no footer, no tracking). We did this and dropped it: the author cannot see the footer
  or catch a broken link wrap before the send.
- **Live tokens in a test**: a test would record clicks and unsubscribes against nobody.
