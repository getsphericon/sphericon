---
status: accepted
build: [2508]
---

# An expired signed link is Gone

> Amends the 400 of rule 15 in `docs/standards/review-rules.md`: a reference that is unknown or
> broken stays `invalid_reference`, an expired one no longer does.

A mailed link a person opens (a confirmation, ADR 0013; an email verification, ADR 0229) is a signed
reference. One that aged out answered two ways: a hand-built 410 in one handler, and the broken
link's 400 in the other, so the page could not tell the person the link only expired.

## Decisions

- **The kernel's refusal kinds gain Gone**: a resource that existed and is no longer usable. The
  shared problem mapper answers it 410 with the code `gone` and the refusal's translated message
  (`validation.Gone`).
- **An expired signed link is Gone**, whichever module reads it. A broken or forged link keeps
  `invalid_reference` (400).
- **An expired credential on an authenticated request keeps its 401** (ADR 0061): a link is not a
  credential.
- **No handler writes the 410**: it returns the module's refusal, like every other.

## Consequences

- The confirmation and verification pages tell an expired link from a broken one and offer a new link.
- Rule 15 lists 410 beside the other statuses.
