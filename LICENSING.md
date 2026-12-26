# Licensing

## Core

The [Elastic License 2.0](LICENSE) (ELv2) covers this repository except for the SDKs
and third-party components listed below. The core is source-available.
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

The [browser SDK](packages/analytics/LICENSE) and the [server SDKs](sdks/README.md), which live in
repositories of their own, each carry the MIT license. You can include them
in commercial applications. Keep the MIT notice with copies or substantial portions.

## Enterprise

Enterprise features are not in this repository, and the binaries, images and chart built from it
hold none of them. They come in a separate distribution under a commercial license and need a
valid subscription.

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
