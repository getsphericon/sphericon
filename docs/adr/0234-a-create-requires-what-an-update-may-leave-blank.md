---
build: [2451]
---

# A create requires what an update may leave blank

An Integration's create and the save of its credentials took one config model. A secret in it may be blank on a
save, which keeps the stored one, so the model required no secret, and neither did the create: an empty create
form showed an error under its From address only, whose format is checked, and the server refused the blank
secrets one at a time after the submit. Fields whose blank means nothing (an SES region, an SMTP host) were not
required anywhere.

## Decision

- **A create takes the shape an update takes, and requires what the update may leave blank.** A write-only secret
  is blank on an update to keep the stored one; a create has no stored one, so it requires it. The console's form
  shows every missing field on Submit, as `docs/standards/ui.md` asks.
- **A field whose blank means nothing is required everywhere**, on a create and on an update.
- **A Provider's own settings follow the same rule through its manifest**: the schema says what is required, and
  an editing form does not require a stored secret
  ([[0307-a-providers-setup-is-standard-json-schema-drawn-by-rjsf-and-checked-by-a-validator]],
  [[0319-the-app-has-no-code-for-a-particular-provider]]).
- **A requirement that depends on another field's value stays the server's.** The contract requires a field of a
  create; it cannot require one by the value of another. A new http Action or HTTP step inside an update (told
  apart by its `id`) needs its URL: the server refuses it on its field, and the form shows the refusal under it
  after the submit.

## Considered options

- **The create's secrets left to the server**: the form shows them a submit late, one by one.
- **`extends` with the secret fields overridden**: emitted as `allOf`, which ogen takes worse than a flat model.
- **Visibility (`Lifecycle.Create`)**: it filters properties, but changes no constraint.
- **A config model per Provider in the contract**, a Twilio one for each kind of credential and one for an
  SES-compatible service. We did this and dropped it: the app has no code for a particular Provider (ADR 0319).

## Consequences

- The domain module still refuses blank credentials (ADR 0107).
