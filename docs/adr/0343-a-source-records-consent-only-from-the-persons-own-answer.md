---
status: accepted
build: [3463]
---

# A source records consent only from the person's own answer

Extends [[0339-a-business-event-is-about-one-person-and-creates-a-contact-as-a-claim]].

Incoming data never grants marketing consent, with one exception: a native adapter of a service
that records each person's own answer to a consent question, such as an ad lead form or a form
builder. The mapping source of ADR 0341 still refuses every consent field. For such a
service the Workspace names which question of a form means marketing consent. A lead whose answer to it is
ticked records an `imported` Confirmation, with the question's wording and the form as its source.
Every other lead arrives without consent. A question the form makes required is ticked by everyone
who submits, so it shows no choice: the Workspace is warned and no consent is recorded from it.

Subscribing every lead of a form at once, on the Workspace's word, is not offered. Platforms that
offer it, and those that keep the answer only as a property, were compared; recording the answer
of each person with its wording is stricter than both and is what sender guidelines ask for.
