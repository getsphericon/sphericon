---
status: accepted
build: done
---

# The core uses ELv2 and the SDKs use MIT

> **Refined by [[0400-an-edition-is-a-module-outside-this-repository]]:** `ee/` and its license left this
> repository.

> Amends [[0014-open-core-boundary]] for licensing only.

The core remains free for an organization running its own marketing. AGPLv3 allows a third
party to sell access to an unchanged deployment. We want to reserve the right to provide
substantial application functionality as a hosted or managed service. The
[Elastic License 2.0](../../LICENSE) provides that restriction. This makes the core
source-available. Earlier distributions keep their original terms.

The SDKs run in customers' applications. Each ships with an MIT license so integrators
can distribute them with their own software. The Enterprise terms
continue to apply to Enterprise code. No free feature moves to Enterprise and no new
key or network check is required. [Licensing](../../LICENSING.md) lists the boundaries.
