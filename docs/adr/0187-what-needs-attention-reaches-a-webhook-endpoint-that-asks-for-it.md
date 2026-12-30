---
build: [1764, 1765, 1766]
---

# What needs attention reaches a Webhook endpoint that asks for it

What stops a Workspace's mail is shown in the console, in Needs attention (ADR 0209) and the banners, and some of it is
mailed to the owners. None of it reached a machine, so an agent or a monitoring system that drives a Workspace learned
that sending stopped only by polling. Email platforms tell owners by email or in the app; Amazon SES's Virtual
Deliverability Manager is the machine-readable precedent: it publishes an advisor recommendation as "open" and "resolved".

## Decisions

- **What stops mail is published as it starts and as it ends**: `needs_attention.opened` when an item of severity blocked
  appears and `needs_attention.resolved` when it leaves, each with the item's kind, the object it is about, when it
  started, and an id stable for that opening, so a receiver can drop a redelivery. Items that only slow mail or record a
  past failure are not published: they open and close in the course of normal sending, or leave the list by the clock.
- **An item about no object of its own is published as about the Workspace**: a missing postal address or Consent statement.
- **A suspension of the Workspace and a Staff hold** are published the same way, as two more blocked kinds, though the
  console shows them as banners and not as items.
- **Needs attention stays a live read.** A job per Workspace, run every few minutes and only for a Workspace with a
  Webhook endpoint whose filter names these events, compares it with the blocked items it saw open last time and writes
  the events and the new set in one transaction. Its first run for a Workspace, and its first after no endpoint named
  them, only records the set: a receiver learns the state at that moment by reading Needs attention. An item that comes
  and goes between two runs is not reported.
- **A Webhook endpoint receives them only when its filter names them**, as an Audit entry (ADR 0105): an endpoint with no
  filter keeps receiving the Events alone.
- **`/api` reads Needs attention** too, so an agent over MCP, which receives no webhook, can ask what stops the mail.

## Considered options

- **An event from each module at the moment of its change**: a new event per kind, and a kind that forgets to publish one is
  silently missing. Needs attention already says in one place what needs a person.
- **Owners' email and the console only**: the agent that started a send cannot learn that it stopped.
