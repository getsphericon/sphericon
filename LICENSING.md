# Licensing

## Core

The [Elastic License 2.0](LICENSE) (ELv2) covers this repository except for the SDKs,
Enterprise code and third-party components listed below. The core is source-available.
You can run it on your infrastructure for free, including for your own business,
without a license key. You can modify and redistribute it under ELv2.

You may not offer a hosted or managed service that gives third parties access to any
substantial set of Sphericon features. The same restriction applies when customers
access those features through your own interface or API. For example, a store can run
its own campaigns and hire a consultant to maintain its installation. Selling access
to a hosted campaign builder and audience manager requires separate permission.

Keep license controls and notices intact. See the full terms in [LICENSE](LICENSE).
Earlier versions retain the licenses under which they were distributed.

## SDKs

The [browser SDK](packages/analytics/LICENSE), [Node.js client](packages/node/LICENSE)
and [server SDKs](sdks/README.md), which live in repositories of their own, each carry the MIT license. You can include them
in commercial applications. Keep the MIT notice with copies or substantial portions.

## Enterprise Edition

The [commercial license](ee/LICENSE) covers `ee/` and files explicitly marked with the
sphericon Enterprise Edition License. Production use of Enterprise features requires a
valid subscription covering that use.

## How Enterprise ships

Enterprise code is compiled into the **same single binary** as the core; its features
remain locked until a valid license key is present at runtime. We distribute one
artifact for everyone — there is no separate enterprise build. The one exception is the
Analytics store (ADR 0347): it runs as a process of its own from an image of its own, because its
database engine needs native code the static core binary does not carry. It is locked by the same
license key.

## Third-party code in the repository

The `migrations/*_river_*.sql` files carry the SQL of [river](https://github.com/riverqueue/river)
verbatim (river's versions 1 to 8; later versions run river's own migrator). river is licensed under the Mozilla Public
License 2.0, which applies to those files; the rest of the repository keeps its own license.

`internal/kernel/addresscheck/lists_gen.go` carries the disposable domains and role accounts of
[email-verifier](https://github.com/AfterShip/email-verifier) (MIT License, Copyright (c) 2020
AfterShip), whose disposable domains come from
[disposable-email-domains](https://github.com/disposable/disposable-email-domains) (MIT License,
Copyright (c) 2017 Andrei Simionescu, Copyright (c) 2017 Stefan Meinecke, greenSec GmbH). The MIT
License applies to those lists; the file quotes email-verifier's license in full.

## Questions

For commercial licensing or an Enterprise subscription, contact the sphericon team.
