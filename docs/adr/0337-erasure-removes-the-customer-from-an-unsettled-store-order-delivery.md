---
build: [3482]
---

# Erasure removes the person from an unsettled Business event delivery

## Context

A Business event delivery that waits or has failed is kept with its content until it settles, for as
long as that takes: behind a paused Connection, or failed until a Member retries or discards it
([[0324-a-stores-order-delivery-is-a-receipt-once-it-is-settled]]). The content names a person: an order's customer, or
whom an Identify or a Track is about, with their address, phone and traits
([[0336-data-sources-receive-events-independently-of-imports]]), sometimes by the service's own id alone. If neither an
Erasure nor a Privacy request ([[0021-gdpr-erasure-and-export]]) looked at deliveries, an erased person would stay in
the database for as long as the delivery does and, once it is processed, could be made a Contact again.

An Order survives an Erasure without its person: it keeps its amounts and the shop's `order_id` and loses its
Contact (ADR 0064). Deleting a delivery that holds one would lose the Order's revenue unless a reconciliation
fetched it again; keeping the customer would let the data outlive the Erasure, which a store's own deadline does not
allow (Shopify asks an app to act on a customer's redaction within 30 days).

## Decisions

- **An Erasure and a Privacy request remove the person from every unsettled delivery that names them.** The delivery
  stays waiting or failed and settles as any other.
- **An Order stays without its customer.** Every field that names the customer goes from it (email, name, phone,
  address); its lines, amounts and `order_id` stay. Once applied, it is an Order of no known Contact (ADR 0064), and it
  is never taken for the person of the Identify before it.
- **An Identify and a Track of the person go**, content and all, as the Contact's own Events do (ADR 0021).
  Their place in the delivery stays as an ignored operation with the reason `erased`.
- **A delivery is found by the digest of every name it gives a person**: the subject_id, the email and the
  phone of each operation, an Identify's traits included. An Erasure of a Contact looks for all three of
  the Contact's; an Erasure by address looks for the address. The digests are written when the delivery arrives and go
  when it settles. They live no longer than the content they point to, so they are not
  the tombstone ADR 0021 refuses.
- **Whose an operation is follows the order it would be recorded by**: its subject_id, then its email, then
  its phone, and the Identify before it when it names nobody. The first of them that names the person or a
  Contact that stays decides. What an operation of the person names besides them is theirs in the whole
  delivery, unless a Contact that stays holds it: the service's id an Identify ties to the address names the
  person in an Order without an address too.
- **What names a Contact that stays loses only the erased name.** An address a Contact had before may still
  stand in a delivery beside that Contact's subject_id; the operation is that Contact's, and loses the address
  and the properties that repeat it, as an Event does.
- **An Erasure locks the deliveries before the Contact, as their processing does.** It waits for the operation
  being recorded, then resolves whom it erases, so a Contact that operation made is erased with the rest, and
  the two never wait for each other in a cycle. The Workspace lock would order them as well, and would hold
  every delivery of the Workspace for as long as the Erasure runs.
- **The Privacy request lookup counts the unsettled deliveries** that name the address, `unsettledDeliveries`, beside
  the other counts, never their content (ADR 0141).

### A Notification reference

- **A reference about the person ends with the Erasure.** The reference says whom its facts are
  about ([[0340-a-notification-reference-is-kept-before-acknowledgement-and-resolved-after-it]]), and the delivery
  keeps the digests of that address and number, after it is resolved too, beside those its operations name. A
  delivery that keeps a digest of the person that none of its operations carries is of a reference about them.
- **Unresolved, it is settled as ignored**, one operation with the reason `erased` standing for the reference, and
  it drops its facts. A read under way meanwhile finds the delivery settled and drops what it read; the reference
  sent again is the same delivery for as long as the settled one is kept.
- **Resolved, every operation that names no Contact that stays is the person's**: an Order stays
  without its customer and an Identify or a Track goes, while what names a Contact that stays loses only the
  erased names. The reference's digests go, and a delivery with nothing left to process is settled with the
  outcome of its operations. So a failed delivery can end, by an Erasure alone, in any state processing ends
  in.
- **A reference that names no one holds no person**, so an Erasure leaves it. What the service answers when it
  is resolved later is new input, as any later Identify is: ADR 0021 blocks no return.

## Considered options

- **Finding a delivery by its order's email only.** We did this and dropped it: a delivery that carries an Identify or a
  Track, or names the person by the service's id alone, kept the person after their Erasure and, once processed, made
  them a Contact again.

## Consequences

An answer that names an erased person and is saved after the Erasure is new input, as any callback is.
