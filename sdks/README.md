# Server SDKs

Clients of the external API for your server. Each has a repository, a version and releases of its
own, and the MIT license. Its README says how to install the client and make the first call:

- [Go](https://github.com/getsphericon/sphericon-sdk-go)
- [Java](https://github.com/getsphericon/sphericon-sdk-java)
- [C#](https://github.com/getsphericon/sphericon-sdk-dotnet)
- [Python](https://github.com/getsphericon/sphericon-sdk-python)
- [PHP](https://github.com/getsphericon/sphericon-sdk-php)
- [Ruby](https://github.com/getsphericon/sphericon-sdk-ruby)
- [Node](https://github.com/getsphericon/sphericon-sdk-node) (`@sphericon/node`)

The browser SDK, [`@sphericon/analytics`](../packages/analytics/README.md), is a part of this
repository.

Every client needs a workspace API token from **Settings → Developers** and calls
`https://api.sphericon.app`. The address of an instance you host yourself is an option of each. The
examples read the token from `SPHERICON_API_TOKEN`.

Every request carries `Sphericon-Version`, the API version the SDK was generated against (the latest
of the contract's `ApiVersion` enum), so a client is answered at that version whatever the
instance's current one is (ADR 0222). A request that names a version the instance does not serve is
refused with `unknown_api_version`, whose `servedVersions` lists the ones it does; that member is
also what keeps the `ApiVersion` enum in the generated models, since Kiota only generates schemas a
body uses.

## How an SDK follows the API

Once a day each repository looks for a new Sphericon release
([`sdk-update.yml`](../.github/workflows/sdk-update.yml)) and generates its client again from the
release's `openapi/external.openapi.json` (ADR 0385). Go uses ogen in client-only mode, Node uses Orval. Kiota
generates Java, C#, Python, PHP and Ruby through [`kiota.jq`](kiota.jq), read from the release too.
Its backing store preserves the distinction between an omitted property and one explicitly set to
null. `mise run check:sdks` runs the generators over the contract as it is here.
