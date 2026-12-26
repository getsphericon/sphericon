# sphericon Enterprise Edition (`ee/`)

This directory holds **sphericon Enterprise** features. Everything under `ee/` is
**source-available but not open source** — it is governed by [`ee/LICENSE`](./LICENSE),
separately from the core under Elastic License 2.0. See
[`../LICENSING.md`](../LICENSING.md) for the boundary.

## What lives here

Commercial, enterprise-targeted capabilities. Planned:

- **RBAC / roles** — fine-grained, role-based access control over a workspace
  (builds on the Membership model, ADR 0004).
- **SSO / SAML / OIDC** — enterprise single sign-on.

## How it ships

Enterprise code compiles into the **same single binary** as the free core. The
features stay locked until a valid **license key** is present at runtime — so we
distribute one artifact to everyone and unlock Enterprise functionality per
subscription (the Cal.com / GitLab model). There is no separate "enterprise build".
The one exception is the Analytics store (ADR 0347), a process of its own built as an image of
its own, since its database engine needs cgo.

Implemented so far: the **Audit log** (`ee/domain/insights/auditentries`, ADR 0022), unlocked by the `audit`
feature of the license key (`ee/licensekey`, set through `SPHERICON_LICENSE_KEY`, [`CONFIGURATION.md`](./CONFIGURATION.md)), and the
advanced-retention control (`ee/usecase/auditlogretention`, `retention` feature): a Workspace's
`retention_days` window, applied to the Audit log by one periodic job.

## Layout

The same tiers as the core (ADR 0102, `docs/architecture/enterprise.md`, "Enterprise Edition layout"): domain
modules in `ee/domain/<context>/<module>`, in the core's contexts, use cases in `ee/usecase/<name>`,
the Enterprise surfaces in `ee/api`, the Edition that assembles them in `ee/ee.go`, and the License
key's gate in `ee/licensekey`. The Enterprise screens of the Staff console are in `ee/console`
(`docs/architecture/frontend.md`, "An Edition's screens"). The contracts of the Enterprise surfaces
are in `ee/typespec` and `ee/openapi`, their servers in `ee/gen`, and `ee/codegen` says what the core's generators write from them. `easement.yml` checks the boundaries: the core never imports `ee/`.
