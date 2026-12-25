# Server SDKs

Each SDK includes its own copy of the MIT license.

Clients of the external API for your server, one per language, each generated from the external
OpenAPI document. Each README says how to install the client and make the first call:

- [Go](go/README.md)
- [Java](java/README.md)
- [C#](csharp/README.md)
- [Python](python/README.md)
- [PHP](php/README.md)
- [Ruby](ruby/README.md)
- [Node](../packages/node/README.md) (`@sphericon/node`), and for the browser,
  [`@sphericon/analytics`](../packages/analytics/README.md)

Every client needs a workspace API token from **Settings → Developers** and calls
`https://api.sphericon.app`. The address of an instance you host yourself is an option of each. The
examples read the token from `SPHERICON_API_TOKEN`.

Every request carries `Sphericon-Version`, the API version the SDK was generated against (the latest
of the contract's `ApiVersion` enum), so a client is answered at that version whatever the
instance's current one is (ADR 0222). A request that names a version the instance does not serve is
refused with `unknown_api_version`, whose `servedVersions` lists the ones it does; that member is
also what keeps the `ApiVersion` enum in the generated models, since Kiota only generates schemas a
body uses.

## Regeneration

Run `mise run generate:sdks` from the repository root after updating the external OpenAPI document.
The full `mise run generate` includes this step. Go uses ogen in client-only mode. Kiota generates
Java, C#, Python, PHP and Ruby. Its backing store preserves the distinction between an omitted
property and one explicitly set to null. Run `mise run test:sdks` to check the packages.
