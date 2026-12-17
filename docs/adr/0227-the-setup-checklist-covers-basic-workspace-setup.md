---
status: accepted
build: done
---

# The Setup checklist covers basic Workspace setup

> Superseded by [ADR 0298](0298-the-first-real-send-completes-setup.md).

The Setup checklist on Overview helps a Member connect a Channel and add a Contact. It used to
follow a Workspace through its first email, which mixed configuration with sending and left
Workspaces using SMS or Telegram with irrelevant email steps.

The checklist completes when the Workspace has any non-archived Integration other than a Test
inbox and at least one Contact from any source. Members can complete either step first. The first
completion still stamps the Workspace permanently, as in [ADR 0073](0073-the-overview-leads-with-what-needs-attention.md).

The Channel action offers Email, SMS and Telegram. Sending domain verification belongs in Domains,
and the Sends block offers creation of either a Broadcast or an Automation. The existing delivery
requirements apply when a Member sends.
