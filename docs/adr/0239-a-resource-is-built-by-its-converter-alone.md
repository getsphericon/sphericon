---
status: accepted
build: [2504, 2512, 2513, 2514, 2515, 2516]
---

# A resource is built by its converter alone

> Amends [[0197-a-response-carries-every-property-it-has-null-when-it-has-no-value]]: no field of a
> response converter is left to its handler, so no handler sets one on its paths.

ADR 0197 let a response converter leave a field to its handler (`goverter:ignore`) when the handler
set it on every path. About 45 fields of the console's and `/api`'s resources were finished that way:
a module's extras beside its row (an Integration's params, a Broadcast's stats), values of the
Instance (the support address, the origins), the Member's permissions, oneOf configs. goverter checks
that every field of a target is mapped, and an ignored field opts out of that check, so a field one
path forgot reached the client as its zero value, and every new handler copied the pattern.

## Decisions

- **A response converter maps every field of its resource.** A handler of a response maps by one
  converter call and assigns no field of its result.
- **A module's view maps by name.** A view that holds a row and its extras is mapped with
  `goverter:autoMap` on the row, so the extras map onto the resource's fields of the same names.
- **A value the module's data does not hold is the converter's context.** The Instance's values and
  the caller's permissions are `goverter:context` arguments of the converter method, read by the
  `goverter:map … | helper` lines that need them.
- **A oneOf field is mapped by a `goverter:extend` function** the converter calls, not by a switch
  in the handler.
- **The lint refuses `goverter:ignore` on a response converter** (`handmapper`). An input converter
  keeps it for a field the request does not carry, such as the actor.

## Considered Options

- **Keep the handler assignments, add a test per resource that every field is set.** Rejected: a test
  covers the paths it runs, goverter's own check covers every method at generation.
- **Wrap every extra in the module's view, the Instance's values included.** Rejected: the module
  would carry values of the surface (origins, the support address) it has no reason to know.

## Consequences

- goverter's generation fails on a resource field nothing maps, so a forgotten field breaks the build.
- Converter methods of resources that need the Instance's values take more arguments; the handlers
  shrink to one call.
