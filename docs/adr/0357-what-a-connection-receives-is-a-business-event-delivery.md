---
status: accepted
build: done
---

# What a Connection receives is a Business event delivery

> Amends [[0324-a-stores-order-delivery-is-a-receipt-once-it-is-settled]] and
> [[0344-the-external-api-finishes-resource-routing]], which call it a store order delivery.

## Context

The first services a Connection received from were shops, and one kept delivery was one paid order. ADR 0336
gave the same Connection a support desk's closed ticket and a form's answer, and one delivery came to hold an
Identify, several Tracks or only a reference to be read later. The record kept the name of its first case, and
the console's API called it an order event, which is already an Event of an Order.

## Decisions

- **The term is Business event delivery**, one for every content. An order in it is an operation, not another
  kind of delivery: no rule, state or screen treats it apart.
- **The name is the same everywhere**: the glossary, the table, `/api` and `/site` (`business-event-deliveries`),
  the MCP tools, the SDKs, the Audit actions (`connection.business_event_delivery_retry`, `…_discard`,
  `…_acknowledge`) and the job kinds. A contract that kept the old word would break ADR 0344, whose resources are
  named as the glossary names them.
- **What describes the content stays**: the `kind` `order.paid`, the outcomes and the token scopes.
- **Its owner is a module of its own**, `businesseventdeliveries`, below the Connections, which ask it what a
  paused Connection keeps; `businesseventintake`, above both, verifies a delivery and records it.

## Rejected

- **A wider definition under the old name**: a closed ticket is no store order.
- **A general term with Store order delivery as its case**: nothing needs the case named.
- **The new term inside and the old one in the contract**: two names of one thing for good, to save one
  regeneration.
