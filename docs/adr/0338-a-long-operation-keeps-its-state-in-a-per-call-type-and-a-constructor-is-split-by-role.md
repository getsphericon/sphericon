---
status: accepted
# prettier-ignore
build: [3484, 3485, 3486, 3487, 3488, 3489, 3490, 3491, 3492, 3493, 3494, 3495, 3496, 3497, 3498, 3499]
---

# A long operation keeps its state in a per-call type, and a constructor is split by role

> Amends [[0104-a-use-case-has-one-call-contract]]: a use case package may export several role
> types, each built by its own `New<Role>`. Amends [[0167-a-domain-operation-has-the-call-contract-of-a-use-case]]
> with a limit on every function's parameters, the unexported ones and the constructors included.
> Builds on [[0112-an-operation-belongs-to-the-module-that-owns-its-subject]] and
> [[0312-a-domain-rule-lives-in-a-stateless-package-and-the-operation-around-it-is-the-shell]].

## Context

At `5f3e974cd6`, 432 functions outside the tests take five parameters or more: 101 take six, 57
seven and 28 eight or more, up to 16. ADR 0167 bounds the exported operations (the context, the
scope and two arguments) and nothing else, and revive's `argument-limit` is off. The long lists sit
in two places.

- **Unexported helpers, about 390.** `outboundmessages` (61) and `automations` (76) lead. `Send`
  splits into some twenty private methods of `*Module` (`sendClaimed`, `claim`, `decideOverCap`,
  `skipUnclaimed`, `renderDecided`, `settle`, `recordSent`), and each takes again the same
  `req, ws, ch, g, dest, targets, msg`: `deliver` takes nine parameters. A `Module` lives as long as
  the Instance and holds nothing of one call, and a scope cannot be stored in it (a transaction
  hands its steps another scope), so the state of the call travels as arguments. 251 of the
  signatures start with the context and the scope; 64 helpers take a time on top.
- **Constructors, 44.** ADR 0167 puts every dependency in the constructor, and ADR 0104 allows one
  `UseCase` per use case package, so the constructor takes the union of what all its operations
  need. `unsubscriberecording.New` takes 16 parameters for about 14 operations of three roles (an
  opt-out by hand, a recorded unsubscribe link with its host, the Preference page); eight of its
  fifteen dependencies are used in one file each. The Preference page alone composes fourteen
  modules, and most of its steps touch one module's subject: tracking consent, a fresh link, a
  return confirmation, lifting an opt-out. `outboundmessages.New` and `users.New` already group
  some of theirs into `Modules` and `Deps` structs, the rest take them one by one.

The standard library keeps the state of one call in a type made for it: `net/http`'s `conn` and
`response`, `encoding/json`'s `decodeState`, `go/types`' `Checker`. The Google Go style guide keeps
the context out of a struct.

## Decisions

- **A long operation keeps its state in a per-call type.** The exported method makes an unexported
  value (`send{m, req, ws, ch, g, dest, existing}`) holding the module and the facts its steps share,
  and the steps are its methods. It lives for the call and is never stored.
  - The context and the scope stay arguments of every step: a step inside a transaction takes the
    transaction's scope, and a stored scope would write past it.
  - A value a step produces (`claimed`, `rendered`, `delivery`) is passed to the next step as an
    argument, not set on a field, so no field is read before it is set.
  - The time is not stored in it. A step reads the module's clock where it needs the time: a lease
    fence, a `sent_at` and an observation after a provider's answer need the time of that moment,
    not of the call's start. A time is passed only when several writes of one step must carry the
    same instant.
  - A decision that turns on no write moves out to a stateless package as ADR 0312 says; the
    per-call type is the shell around it.
- **A constructor wider than the limit is split by role.** A use case package may export several
  role types, each with its own `New<Role>` and the methods of that role; `callshape` checks each
  type as it checked `UseCase`. This replaces ADR 0104's one-`UseCase` rule and leaves its call
  contract as it is. `unsubscriberecording` becomes three roles: an opt-out by hand, a recorded
  unsubscribe link with its host, and the Preference page.
- **A use case composes; a step on one module's subject moves to that module** (ADR 0112). From the
  Preference page: refusing and granting tracking go to `engagementtracking`, asking for a fresh
  link and its availability to `preferencerequests`, asking for a return confirmation to
  `confirmationrequests`, lifting an opt-out from a source to `unsubscribes`, the narrowing link to
  `outboundmessages`, the bot's label to `integrations` and whether a Contact holds a destination to
  `contacts`. The page keeps the assembly of its view, the list of sources across sending, Topics and
  Automations, and the check of the link, with about eight dependencies.
- **A named dependency struct is for an orchestrator only.** A use case whose work is to call many
  modules (`contacterasure`, `userdeletion`, `needsattentionreport`) takes one struct named for what
  it groups. A struct is no substitute for a split, and a catch-all such as `outboundmessages.Modules`
  is taken apart. The review keeps this; no analyzer does.
- **One limit for every function.** revive's `argument-limit` checks every function, the
  constructors included; the context and the scope count. It starts at 9 and steps down to 8, 7 and 6. A package not yet converted is listed in `linters.exclusions.rules` of `.golangci.yml` by its
  path, and each step down rebuilds the list; no check of its own watches it. `internal/testhelper`
  is checked like any package; `_test.go` files are not, as for `cyclop`.
- **The wiring stays as it is**: `samber/do` with explicit providers. `do.InvokeStruct` fills a
  struct by reflection and shortens no list.

## Consequences

- `docs/architecture/modules.md` (the per-call type, the role types), rule 5 of `CODING_STANDARDS.md`
  and review rule 5 (the limit, the role types in `callshape`) change with the tickets that build them.
- The packages convert one by one, the widest first: the linter at 9 with its exclusion list, then
  `outboundmessages`, `automations`, `sending/integrations` and `unsubscriberecording` with its split
  and moves.
- How wide a module itself may be (`outboundmessages.Module` holds 35 fields) is not decided here.

## Rejected

- **One time read per call, held in the per-call type**: it removes the time arguments, but the
  lease fences and the timestamps written after a provider's answer would carry the start of the
  call.
- **A dependency struct for every wide constructor**: it shortens the list and keeps the union of
  unrelated roles behind it.
- **`do.InvokeStruct`, Wire or fx in place of the constructors**: they bless a parameter struct, and
  `InvokeStruct` drops the constructor ADR 0167 relies on.
- **One use case package per role**: the roles of one subject share their helpers (the Preference
  page's link check), which would move to a third package.
- **A constructor limit in `callshape`, or a CI check that the exclusion list only shrinks**: an
  analyzer and a check of our own where revive's rule and the review do the work.
- **`new-from-rev`**: it never touches the code already written, which new code copies.
