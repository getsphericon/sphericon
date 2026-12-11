---
status: accepted
build: [2451]
---

# A create requires what an update may leave blank

> Amends [[0206-the-site-contract-takes-a-console-forms-values-as-they-are]]: "a create takes what
> an update takes" becomes "a create takes the shape an update takes, and requires what the update
> may leave blank".

An Integration's create and the save of its credentials took one config model. A secret in it may be
blank on a save, which keeps the stored one, so the model required no secret, and neither did the
create: an empty create form showed an error under its From address only, whose format is checked,
and the server refused the blank secrets one at a time after the submit. Fields whose blank means
nothing (an SES region, an SMTP host) were not required anywhere. A Twilio config named its
credential in a `credential` field, and a blank API key SID under `apiKey` quietly sent with the
Auth Token.

## Decision

- **A create takes the shape an update takes, and requires what the update may leave blank.** A
  write-only secret is blank on an update to keep the stored one; a create has no stored one, so it
  requires it. The contract says so, on `/site` and `/api`, and the console's form shows every
  missing field on Submit, as `docs/standards/ui.md` asks.
- **One model template, two secret scalars.** A provider's config is written once as
  `…Of<Secret>`, and the create's and the update's models are its instances (`is`): `NewSecret`
  (never blank) in `SiteCreate…ConfigInput` and `Create…ConfigInput`, `KeptSecret` (blank keeps
  the stored one) in the models a save of the credentials or an update takes.
- **A field whose blank means nothing is required everywhere**: an SES region, an SMTP host, a
  Twilio Account SID and sender.
- **A Twilio config's kind is its credential**: `twilioApiKey` (an API key's SID, required, and its
  secret) and `twilioAuthToken` (the Account SID's Auth Token), both of the `twilio` provider, on
  read and write. This is the "union on its credential kind" ADR 0206 named.
- **An SES-compatible service is a kind of its own**: `sesCompatible`, of the `ses` provider, with
  its `endpoint` required on every write; `ses` is AWS and has no `endpoint`. The domain keeps one
  SES config, and a read tells the two apart by whether it has an endpoint, as ADR 0067 already
  does for the Provider limit, which stays the server's to require.
- **A kind of sign-in changes on a save; a kind of service is fixed at creation.** The two Twilio
  kinds sign in to one account through one API, so a save of the credentials may switch them, as
  rotating a key. `ses` and `sesCompatible` are two services with their own Provider limit rules,
  so a save of the other kind is refused, like a config of another provider; within
  `sesCompatible` the endpoint may change, with its secret given again.
- **A requirement that depends on another field's value stays the server's.** The contract requires
  a field of a create; it cannot require one by the value of another. A new http Action or HTTP step
  inside an update (told apart by its `id`) needs its URL, and a Twilio Integration with an API key
  needs its Preset's `auth_token` (a param beside the config): the server refuses either on its
  field, and the form shows the refusal under it after the submit.

## Considered options

- **The create's secrets left to the server**: the form shows them a submit late, one by one.
- **`extends` with the secret fields overridden**: emitted as `allOf`, which ogen and the zod
  generator take worse than a flat model.
- **Visibility (`Lifecycle.Create`)**: it filters properties, but changes no constraint.
- **A Twilio union nested under `kind: "twilio"`, discriminated by `credential`**: TypeSpec refuses
  a union as the variant of an `envelope: "none"` union, and two variants of one `kind`.
- **The Twilio `auth_token` moved into the API-key config**: it is rotated apart from the
  credentials (a retiring value stays valid until retired), which the Preset's params already do;
  the token would have two homes.

## Consequences

- The domain module still refuses blank credentials (ADR 0107); over HTTP the contract refuses them
  first, every field at once.
- An `/api` create with a blank secret or region is a 400 at decode, and a Twilio config names its
  credential by `kind`: the changelog says so.
