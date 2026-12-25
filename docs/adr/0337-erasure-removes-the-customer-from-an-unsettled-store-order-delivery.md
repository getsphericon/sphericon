---
status: accepted
build: [3482]
---

# Erasure removes the customer from an unsettled store order delivery

> **Amended by [[0357-what-a-connection-receives-is-a-business-event-delivery]]:** the record is a Business event
> delivery, and the Privacy request counts them as `unsettledDeliveries`.

Amends [[0021-gdpr-erasure-and-export]] and
[[0324-a-stores-order-delivery-is-a-receipt-once-it-is-settled]] (what an Erasure and a Privacy
request reach).

## Context

ADR 0324 keeps a Store order delivery that waits or has failed, with its order, until it settles, for as
long as that takes: behind a paused Connection, or failed until a Member retries or discards it. The order
names its customer: their email address and whatever else of them the store sends. Neither an Erasure
nor a Privacy request looks at deliveries, so a person erased while one of their orders waits stays in
the database for as long as the delivery does.

The Order itself already survives an Erasure without its person: it keeps its amounts and the shop's
`order_id` and loses its Contact (ADR 0064). An Order never creates a Contact, so a delivery applied
after an Erasure becomes an Order of no known Contact, not the erased person back. Deleting the delivery
instead would lose the Order's revenue unless a reconciliation fetched it again; keeping the customer
would let the data outlive the Erasure, which a store's own deadline does not allow (Shopify asks an app
to act on a customer's redaction within 30 days).

## Decisions

- **An Erasure and a Privacy request remove the customer from every unsettled delivery of the address.**
  Every field that names the customer goes from the delivery's order (email, name, phone, address); its
  lines, amounts and `order_id` stay. The delivery stays waiting or failed and settles as any other: once
  applied, its Order is one of no known Contact (ADR 0064).
- **A delivery is found by a hash of its customer's email**, written when the delivery arrives and
  cleared with the order when it settles. It lives no longer than the order it points to, so it is not
  the tombstone ADR 0021 refuses.
- **The Privacy request lookup counts unsettled deliveries** of the address beside the other counts,
  never their content (ADR 0141).

## Amendment: every name of the person, and every operation

The decisions above were written for orders. A delivery also carries what identifies and tracks a person
([[0336-data-sources-receive-events-independently-of-imports]]), with their address, phone and traits, and
may name them by the service's own id alone. Found by an order's email only, such a delivery kept the
person after their Erasure and, once processed, made them a Contact again.

- **A delivery is found by the digest of every name it gives a person**: the subject_id, the email and the
  phone of each operation, an Identify's traits included. An Erasure of a Contact looks for all three of
  the Contact's; an Erasure by address looks for the address. The digests go when the delivery settles, as before.
- **Whose an operation is follows the order it would be recorded by**: its subject_id, then its email, then
  its phone, and the Identify before it when it names nobody. The first of them that names the person or a
  Contact that stays decides. What an operation of the person names besides them is theirs in the whole
  delivery, unless a Contact that stays holds it: the service's id an Identify ties to the address names the
  person in an Order without an address too.
- **An Identify and a Track of the person go**, content and all, as the Contact's own Events do (ADR 0021).
  Their place in the delivery stays as an ignored operation with the reason `erased`. An Order stays without
  its customer, and is never taken for the person of the Identify before it.
- **What names a Contact that stays loses only the erased name.** An address a Contact had before may still
  stand in a delivery beside that Contact's subject_id; the operation is that Contact's, and loses the address
  and the properties that repeat it, as an Event does.
- **An Erasure locks the deliveries before the Contact, as their processing does.** It waits for the operation
  being recorded, then resolves whom it erases, so a Contact that operation made is erased with the rest, and
  the two never wait for each other in a cycle. The Workspace lock would order them as well, and would hold
  every delivery of the Workspace for as long as the Erasure runs.
- **A Notification reference about the person ends with the Erasure.** The reference says whom its facts are
  about ([[0340-a-notification-reference-is-kept-before-acknowledgement-and-resolved-after-it]]), and the delivery
  keeps the digests of that address and number, after it is resolved too, beside those its operations name. A
  delivery that keeps a digest of the person that none of its operations carries is of a reference about them.
  Unresolved, it is settled as ignored, one operation with the reason `erased` standing for the reference, and
  it drops its facts. Resolved, every operation that names no Contact that stays is the person's: an Order stays
  without its customer and an Identify or a Track goes, while what names a Contact that stays loses only the
  erased names. The reference's digests go, and a delivery with nothing left to process is settled with the
  outcome of its operations. So a failed delivery can end, by an Erasure alone, in any state processing ends
  in. A read under way meanwhile finds an unresolved delivery settled and drops what it read; the reference
  sent again is the same delivery for as long as the settled one is kept.
- **A reference that names no one holds no person**, so an Erasure leaves it. What the service answers when it
  is resolved later is new input, as any later Identify is: ADR 0021 blocks no return.

## Consequences

An answer that names an erased person and is saved after the Erasure is new input, as any callback is.
