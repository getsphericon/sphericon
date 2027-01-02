---
build: [3146, 3147, 3148, 3149]
---

# A Provider's setup is standard JSON Schema, drawn by RJSF and checked by a validator

> Builds on [[0066-the-app-covers-every-capability-a-user-has]] (a dynamic schema is drawn by a
> ready-made library), [[0205-a-console-form-is-a-tanstack-form-and-its-save-blocks]],
> [[0206-the-site-contract-takes-a-console-forms-values-as-they-are]],
> [[0293-one-provider-implementation-runs-embedded-or-over-grpc]] and
> [[0298-the-first-real-send-completes-setup]]. One submission calls one operation
> ([[0305-the-console-reads-business-decisions-and-submits-one-operation]]).

A Provider's manifest describes the fields a Member fills in (an account's credentials, a sender's
settings) in JSON Schema, and sphericon read it through two hand-written subsets, one on the server
and one in the console. A manifest outside a subset gave an empty form with no reason, a refused value
came back as one general error, and `getsphericon/integrations#8` names a closed list with `oneOf` of
`{const, title}` and declares `$schema` 2020-12, which both subsets reject. ADR 0066 had decided the
other way: a ready-made library draws a dynamic schema.

## Decisions

- **The server checks values with `santhosh-tekuri/jsonschema/v6`**, the validator `integrations`
  tests its schemas with. The provider catalog compiles each account and use schema as 2020-12,
  never loading a reference outside the document. The hand-written subset parser and value check go.
- **The app's own rules are checked on the compiled schema**, narrower than JSON Schema where storage
  and the executors need it: the root is an object with properties that takes none it does not
  declare, and every property is a string, since settings travel as strings. A schema that does not
  compile or breaks these rules gives the Provider the setup status `unsupportedProvider` with no
  form; nothing is dropped silently. The catalog entry says why in `unsupported`: a `problem` of a
  closed set (`doesNotCompile`, `tooLarge`, `rootNotObject`, `rootNotClosed`, `propertyNotString`,
  `propertyNameNotPlain`, `requiredNotDeclared`) and, where the problem concerns one, its `property`.
  The console words each problem itself; no validator text and no value reaches the contract (the
  catalog logs the validator's text for the operator).
- **The vendor keywords the server acts on stay annotations** read from the same schema:
  `x-identity` (with `x-identity-until` on a field, the part of its value before that marker is the
  identity, a bot id in front of its token's colon), `x-callback`, `x-callback-only`, `x-options` (`source`,
  `dependsOn`, `exclusive`), and the Provider-specific sender rules.
- **A request gives the secrets apart from the plain values**: the fields the schema marks `writeOnly`
  in `secrets`, every other one in `values`, side by side, for an account's access, a sender, an
  Inbound adapter and the settings of direct callbacks. So the contract can mark each secret as a
  password (`@secret`), which a map that mixes the two cannot say truthfully, and a generated client
  or a log filter tells a credential without the manifest. The server refuses a field sent in the
  other map, joins the two and checks them as the one object the schema describes, so a rule may span
  both; what it stores and sends to the Provider is that object. The parameters of a topic
  or of a stream's import have no `secrets`: a Provider whose manifest marks a topic's `writeOnly` cannot be set
  up, and an import refuses a stream's.
- **A refusal names its fields.** A Connection's `authorization` is checked with the compiled schema;
  each refused field is reported at its own path (`/authorization/values/region`,
  `/authorization/secrets/apiKey`, ADR 0206), and a problem
  with no field (a rule of the root, such as `not` or `dependentRequired`) is a refusal of the whole,
  reported at `/authorization/values`. What the Provider refuses of the account as a whole is
  reported at `/authorization`. The validator asserts `format`, as the console's does. Errors are
  worded from the kind of the failure, with the field's `title`, and never carry the value; a
  refusal is a 400 (rule 15), never a 422. The console words its own validation errors the same
  way, from the kind of each failure, not with Ajv's text. A sender option lookup uses the same schema with the looked-up field left out of
  what is required.
- **`x-i18n` is removed**: no manifest fills it, and field text is the manifest's `title` and
  `description` as given.
- **The console draws the fields with react-jsonschema-form (RJSF) and its Mantine theme**, at
  `7.0.0-beta.5` for `@rjsf/core`, `@rjsf/utils`, `@rjsf/mantine` and `@rjsf/validator-ajv8`, pinned
  exactly. 6.x is not an option: its Select and Password widgets drop a field's `description`, where a
  setup field says where to find the value (fixed in 7 by rjsf-team/react-jsonschema-form#5320, never
  backported). The validator is the 2020-12 entry point of `@rjsf/validator-ajv8`
  (`@rjsf/validator-ajv8/2020`, which bundles `ajv-formats`); the root entry fails every validation on
  a 2020-12 schema. A pnpm `overrides` entry beside the BlockNote ones widens the theme's Mantine peer
  ranges (`>=9.6.3` excludes the Mantine 10 prerelease the console uses) for `@mantine/core`,
  `@mantine/hooks` and also `@mantine/dates`, which the theme takes as a peer too, with its drop condition: Mantine 10 stable, or
  rjsf-team/react-jsonschema-form#6243 released. Each `@rjsf/*` bump reads that beta's changelog
  first, since v7 is a beta that breaks between betas.
- **The RJSF form is embedded in the step's TanStack form** as the value of one field (`authorization`
  for a Connection) or of two side by side (a sender's `values` and `secrets`), which the form holds
  as the contract has them and RJSF draws as one object: a `div`
  instead of a nested `form`, `formData` and `onChange` bound to the field, the field's submit
  validator calling RJSF's `validateForm`, RJSF's error list off, server refusals passed in as
  `extraErrors`. The rest of the step stays a TanStack form (ADR 0205), whose validation
  timing holds here too: RJSF's `liveValidate` is off until the step's first submit, then `'onChange'`, set once in the
  component that draws the fields (`SchemaForm`, under the three field components the shared form setup binds). What the library does, checked in the page
  tests, differs from the plan in four places. The Mantine theme's object template already draws a
  refusal of the whole object, so none is drawn by hand. In 7.0.0-beta.5 `extraErrors` block a
  submit until cleared, and the field's own validator runs before the form has dropped the last
  refusal, so a second submit of unchanged values would never reach the server: the refusals are
  passed as warnings (`extraErrorsAreWarnings`), which show the same and block nothing. RJSF fills
  defaults in without calling `onChange`, so a new form's field starts from the schema's defaults,
  and an editing form drops them. And a submit stops at the fields of the step's own schema before
  it asks the field's validator, so the component has RJSF validate on each submit it counts.
  Fields shown up front and fields under Advanced settings (ADR 0298) are two RJSF forms of the
  same schema over the same field.
- **The uiSchema is generated from the schema, never written per Provider**: `writeOnly` gives the
  password widget (RJSF does not read `writeOnly`), `examples` gives our known-values widget,
  `x-options` gives our options widget, and RJSF's submit button is hidden.
- **Two widgets of our own, each for what RJSF cannot meet.** Known values: a Mantine `Autocomplete`
  over `examples`, named by `x-labels`, taking any other value; RJSF's theme draws `examples` as a
  browser `datalist` without names. Options: the searchable, paged list loaded from the saved
  account's sender options, keyed by the fields in `dependsOn` read through `formContext` (the form's
  own values, with the saved Connection); RJSF has no pattern for options loaded from a server. A
  choice is dropped when a field it depends on changes, and the server refuses one that no longer fits.
- **An SMS sender's settings are one object** of string settings as the Provider's SMS use schema
  describes it, replacing `from` plus `dependencies` in
  `ConnectedSmsConfigInput` and `ConnectedSmsConfig`; the form holds it as it is (ADR 0206). No setting is
  secret. A `from` chosen from the Provider's options stands only beside the fields the options depend on; one typed
  by hand may stand beside any other static field, as Telnyx's kind of sender does.
- **An editing form keeps stored secrets**: they start blank and not required. RJSF leaves an
  emptied field out of its data, so the console filters nothing of its own and a blank secret is not
  sent, and the server keeps the stored one. No read shows a stored secret: a sender's values, as an
  account's settings, leave out what its schema marks `writeOnly`, and a manifest whose identity field
  is `writeOnly` is refused, since the identity is shown wherever the sender is. A render that throws is caught by an error boundary and shown as the setup failing. The
  console no longer decides whether a schema is supported: it draws the form for a Provider whose
  setup status is a setup flow. A Provider with `unsupportedProvider` stays in the picker marked
  as one that cannot be set up, with the reason, and its page says so and shows no form.

## Consequences

- A new keyword in a manifest, in standard JSON Schema, needs no change in sphericon; a Provider's
  `oneOf` list reaches the Member as a select with readable names.
- The Provider's text is English, the manifest's; translating it is out of scope.
- Fields of a type other than string, nested objects and arrays stay unsupported: storage and the
  executors take strings.

## Considered options

- **Keep the two subsets and extend them with `oneOf`.** Every keyword a manifest adds is then a change
  in two places, which is what hid the problem.
- **RJSF 6.x.** Stable, but it drops the description of a choice and a secret.
- **Draw a closed list with `enum` and `x-labels`.** Not standard: a generic renderer cannot name the
  values.
