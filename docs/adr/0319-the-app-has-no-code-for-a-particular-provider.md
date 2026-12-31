---
build: [3316, 3317, 3318, 3319, 3320, 3321, 3322, 3323, 3324, 3325, 3326, 3327, 3328]
terms: [Built-in provider]
---

# The app has no code for a particular Provider

Builds on [[0254-a-providers-inbound-callbacks-are-parsed-by-its-go-adapter]],
[[0058-a-test-inbox-is-a-provider-the-send-path-does-not-know]], [[0297-settings-group-provider-uses-by-task]]
and [[0298-the-first-real-send-completes-setup]].

The contract, the backend and the console grew a typed config kind per Provider: a sender's fields
for SMS, Telegram checks, an SES configuration-set warning, setup steps chosen by a Provider's id.
Each new Provider then needs a change in the TypeSpec, the core and the console, and the
differences between Providers are spread over three codebases. ADR 0293 already moved the
adapters into the `integrations` module and ADR 0307 made a Provider's setup a JSON Schema in its
manifest. This finishes that line: the app knows Channels and Capabilities, never a Provider.

## Decisions

- **No branch on a Provider.** The contract (TypeSpec), the backend core and the console never
  branch on a `providerId` or a Provider-specific kind. Every difference between Providers is data
  in the Provider's manifest, served in the provider catalog, or code in its adapter in the
  `integrations` module, embedded or over gRPC (ADR 0293). A Provider id appears only in fixtures,
  tests and docs.
- **The manifest carries the differences**, in the existing manifest message and with no new
  service:
  - a **use schema per sending Capability**, `useSchemas` keyed by Capability (`emailSend`,
    `smsSend`, `telegramBot`), which generalizes today's `smsSendSchema`; its values are strings,
    checked as ADR 0307 says;
  - the field of a use schema annotated `x-identity` is the address the sender is shown by;
  - `sendersPerAccount`, `one` or `many`, and the noun for an account (for example "bot"), which
    replace the Telegram checks;
  - the **Built-in provider** flag;
  - the list of Inbound adapters the Provider accepts, each with its name, signing scheme and
    secret schema.
- **The adapter parses, verifies and checks.** Parsing and verifying a callback (ADR 0254) and the
  connection check are methods of the adapter. The core keeps interpreting the three facts of
  ADR 0254 (Delivery notice, Inbound message, Reachability change) and keeps the generic
  `ConnectionCheck` shape.
- **A sender warning is a code and a property.** A warning is a code from a closed set plus the
  `property` of the schema it concerns; the console words it from the code and the field's title,
  as ADR 0307 does for refusals. A Provider-specific field such as an SES configuration-set warning
  goes.
- **Setup steps never come from a Provider id.** The steps on an account's page come from the
  Channel (a Sending domain and business details for email) and from Capabilities (delivery
  notifications when the adapter takes callbacks).
- **The Inbound adapter is one setting** of every sender whose Provider takes callbacks, with the
  manifest's list as its options. A list of one entry is no special case.
- **A test reads the catalog.** A CI test takes the Provider ids from the catalog and fails when one
  appears in the app's source, backend or TypeSpec outside fixtures and tests. It reads the data
  files too, and leaves out by name those that are reference data: the link suffixes of the ad
  platforms and the lists a visit's Source is read by. They hold for a platform nobody has connected,
  and nothing branches on them by Provider.
- **Greenfield.** The typed config kinds are removed at once, the fixtures are rewritten and no
  data is migrated.

## Considered options

- **Typed kinds per Provider in the contract, the core and the console.** This is the present
  design. A new Provider costs a change in each, and the differences between two Providers are found
  by reading all three.

## Consequences

- A new Provider is a manifest and an adapter in the `integrations` module, with no change in this
  repository.
- A feature that only one Provider has needs a Capability, a schema property or a code of the
  closed sets above, so that the next Provider can use it.
