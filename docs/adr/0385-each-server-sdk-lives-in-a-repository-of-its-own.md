---
build: done
---

# Each server SDK lives in a repository of its own

> Builds on [[0291-the-core-uses-elv2-and-the-sdks-use-mit]] (the licenses). The browser SDK stays in this
> repository.

## Context

The clients of the external API are generated here on every change of the contract and committed. `sdks/` is half of
the repository's files, and the reference of the Node client alone is 7 MB that changes with almost every edit of the
API. Readers of a pull request scroll past it, and CI builds six more toolchains.

It serves the integrator no better. Composer takes a package only from the root of a repository, Java and C# are
installed from a sparse checkout, and an SDK has no version or changelog of its own.

## Decisions

- **A public repository for each server SDK**: `sphericon-sdk-node`, `sphericon-sdk-go`, `sphericon-sdk-java`,
  `sphericon-sdk-dotnet`, `sphericon-sdk-python`, `sphericon-sdk-php` and `sphericon-sdk-ruby`. The name says `sdk`
  because the app is open too, and written in Go: `sphericon-go` would read as the server. Each starts from a fresh
  commit that names the commit it was copied from.
- **The browser SDK stays in `packages/analytics`.** The server embeds the script built from it, and the form editor
  draws with its blocks: it is a part of the app.
- **An SDK is generated in its own repository from the contract of a release**, read at the release's tag, together
  with the filter that prepares it for Kiota. The tag is in the file `OPENAPI_VERSION`. The contract and its
  filters stay here.
- **A daily job there takes the newest release.** It regenerates, builds and tests, and lands the change on `main`; a
  failure opens an issue. The job is one reusable workflow kept in this repository. Nothing here holds a token for
  the SDKs' repositories.
- **A person releases an SDK**, by merging release-please's pull request. Its version is its own; its README and each
  release name the Sphericon release it was generated from.
- **A pull request that changes the contract runs the generators** and keeps nothing of their output, so a contract a
  generator cannot read fails here, before a release. A generator can still accept a contract
  that breaks a caller. Compare the external OpenAPI document with the pull request base using
  Vacuum (`mise run check:api-changes`). Report breaks for review so an intentional change and
  its caller updates can land together. Site and Staff ship with their callers.
- **One set of checks runs in every SDK**: the address a client calls, `Sphericon-Version`, a field cleared with null.
- **An SDK is installed from its repository**, by the package manager of its language where that takes a Git
  repository. The Node one therefore commits its build, `dist/`: pnpm refuses to build a package it takes from Git.
- **An SDK needs a token only.** It calls `https://api.sphericon.app`, and the address of an instance someone hosts
  themselves is an option.
- **The Java package is `com.getsphericon:sphericon-sdk`**, with the packages `com.getsphericon.*`: Maven Central
  asks for proof of the domain, and `getsphericon.com` is the project's.

## Considered and left out

- **The SDKs stay, and a job copies each into a read-only repository.** Installation is solved, but the generated code
  still fills this repository, and a contribution has to be moved back by hand.
- **A release here starts the updates.** The SDKs would follow within minutes instead of a day, for a token that
  writes to seven repositories. Several releases in a day would each make an update of every SDK.
- **The SDK takes the app's version.** A fix of the SDK alone would have no number, and an app release that changes
  no operation would still be a new version.

## Consequences

- An SDK follows a release by up to a day.
- An operation and its SDK no longer change in one pull request. A person who needs an unreleased operation calls
  the API directly.
- `demo/brightpath` takes the Node client from its repository.
- The filters that prepare the server's own documents (`sdks/ogen-server.jq`, `sdks/ogen-data-export.jq`) move out of
  `sdks/`.
- The documentation site reads each SDK's README from its repository; its addresses stay.
- Someone who forgets the address of their own instance sends a request, with its data, to `api.sphericon.app`, which
  refuses the token. The READMEs say so first.
