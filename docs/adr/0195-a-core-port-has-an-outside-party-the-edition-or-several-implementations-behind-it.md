---
status: accepted
build: [1950, 1951, 1952, 1953, 1954, 1955, 1956, 1957]
---

# A core port has an outside party, the edition or several implementations behind it

> Enforces [[0112-an-operation-belongs-to-the-module-that-owns-its-subject]] ("a port in front of a
> module of the core is not") and [[0102-the-core-is-layered-and-an-operation-across-modules-is-a-use-case]]
> (a port "is not used to turn a dependency around"), neither of which has been checked.

## Context

ADR 0102 keeps a port for a seam with two real sides. ADR 0112 removes the ports in front of modules
of the core. Nothing checks either rule.

At `ef985ccfb`, a type of the domain or use-case tier is converted to an interface of those tiers at
about thirty places, counted over every conversion: argument, return, assignment and struct field.
Fourteen contradict the two ADRs.

**Eleven are needless.** The module that declares the interface could import its implementation:

| Port                                                | Filled by                                               |
| --------------------------------------------------- | ------------------------------------------------------- |
| `passkeys.Users`, `secondfactors.Users`             | `users.Module`, already imported                        |
| `outboundmessages.Users`                            | `users.Module`                                          |
| `users.Consents`                                    | `consentrecords.Module`, already imported               |
| `users.Prover`                                      | `login.Module`, which imports no domain module          |
| `oauthclients.Admitter`                             | `admission.Module`, which does not reach `oauthclients` |
| `orders.CurrencyAdopter`, `setupchecklist.Recorder` | `workspaces.Module`, below both                         |
| `outboundmessages.HookURLs`                         | `integrations.Module`                                   |
| `outboundmessages.StartLinks`                       | `bindings.Module`                                       |
| `outboundmessages.TrackingHosts`                    | `trackingdomains.Module`                                |

None of the last three imports `outboundmessages`.

**Three turn a dependency around:**

- `emailtemplates.Brands` is filled by `brandkits.Brands`, but `brandkits` imports `emailtemplates`;
- `memberships.StartingSendCap` by `suspension.DefaultSendCap`, but the identity base may import no
  domain module;
- `contactimports.OptOuts` by the use case `unsubscriberecording`, a domain module calling up into a
  use case.

**The rest are legitimate:**

- variants inside one package: `outboundmessages.Content`, `callbackinterpretation.Interpreter`,
  `preset.Certificates`, `upgrade.Source`;
- fills across the edition boundary (ADR 0014): `auditlog.Reader`, `webhookendpoints.Licensing`;
- interfaces two owners implement: `versioneddefinition`'s `Definition` and `Activating`, which the
  Automations and the Rules plug into, and `login.Store`, which the User and the Staff member
  sign-ins implement.

`instancestates.ReleaseSource` fronts an outside party, as ADR 0112 says. Its adapter,
`upgrade.GitHub`, sits in another domain package and fills `upgrade.Source` too. It imports only
the kernel and outside libraries.

A check on the interface's signature would miss `emailtemplates.Brands`, whose signature names no
other module. Wherever the conversion happens, both the interface and the concrete type are known.

## Decisions

- **A type of the domain or use-case tier is converted to an interface of those tiers only in three
  cases:**
  - both are declared in the same package (variants of one module, or an outside party's adapter
    beside the port it fills);
  - the interface is in the core and the type in the Enterprise Edition (the edition boundary);
  - the interface is one that several modules implement, named in the analyzer's list with its
    reason. Today that is `versioneddefinition`'s `Definition` and `Activating`, and `login.Store`.

  A sealed interface (one with an unexported method) is a sum type, not a port, and is not checked.
  A port filled from infrastructure, a driver, the wiring or the harness is untouched.

- **An outside party's adapter lives beside the port it fills, or in infrastructure** when it fills
  the ports of several modules. `upgrade.GitHub` moves to infrastructure.
- **A new analyzer, `coreport`, checks every conversion** in the application module, the wiring
  included: argument, return, assignment, struct field and composite element.
- **The eleven needless ports go**: each module imports the one it asked through the port. **The
  three that turn a dependency around are resolved by ADR 0102's moves**, each in its own change:
  - the Workspace creation hands `memberships` the starting Send cap it read from `suspension`;
  - the Contact import's opt-out moves to the owner of the opt-out, which `contactimports` may import;
  - the brand a Template is rendered with is composed above `emailtemplates`, or the Brand kit's
    read moves below it.
- **Tests run through the real module** where the port goes, as ADR 0112 already says of the
  Transactional send.

## Consequences

- A module's dependencies on the core show in its imports, where easement checks their direction.
- Ports remain the seams with two real sides: an outside service and its test stub, the edition, a
  driver the core hands work to, and an interface several modules implement.
