# The open-core boundary: the core is the whole product one company needs

One question decides where a feature goes: **does a single company need it to send to its own audience?** If it does, it is
in the core, which is free to run. If it only matters to a larger organization, to someone who embeds the app in a product
of their own, or to a regulated or high-volume sender, it is an Enterprise feature and lives in an Edition, outside this
repository (ADR 0400).

## Decisions

- **The core is the whole product**: Automations, tracking and identity, Segments, Broadcasts, Transactional, forms,
  double opt-in, setting up a Sending domain, deliverability figures, integrations, the CSV import, Workspaces and
  Organizations.
- **Nothing in the core is capped.** Contacts, Workspaces, people, sends, the API and webhooks have no limit that a License
  key lifts. An Enterprise feature never limits how actively the product is used.
- **Enterprise is what the shape of an organization asks for:**
  - governance: sign-in through the organization's own identity system (SAML, OIDC), SCIM, Roles composed from
    Permissions, reading the Audit log and setting how long it is kept. The ready-made Roles are in the core;
  - embedding: white-label and the app as a part of someone else's product;
  - scale: warmup automation, dedicated IP addresses, data residency.
- **Speed and volume are in the core**, the Analytics store among them (ADR 0432). Nobody has to leave the core because the
  app got slow.
- **Login security is core**: a Second factor with Recovery codes, a Workspace's Two-factor requirement and the Login
  throttle. A single company needs them to protect its own sign-in.
- **A feature that shipped in the core never moves out of it.** A new Enterprise feature is made in an Edition from the start.

## Considered options

- **Cap or split the product itself** (audience size, automations, tracking, segmentation, the API). The
  core would no longer be the whole product one company needs.
- **Enterprise as sign-in and roles alone.** It leaves out embedding and scale, which one company does not need either.
- **One entitlement for the License key and for what an outside service allows a Workspace** (ADR 0009). A key verified
  offline and an outside service have different lifecycles and ways to fail.
