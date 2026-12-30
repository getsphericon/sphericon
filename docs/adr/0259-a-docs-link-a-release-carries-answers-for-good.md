---
build: done
---

# A Docs link a release carries answers for good

## Context

An Instance is self-hosted and stays on the release it was installed with for months or years. Every
address it shows (the console's help links, the remedy `sphericon doctor` prints, the refusal of an
Upgrade, the Telemetry report's schema page, the `runbook_url` of the Helm chart's alerts) is frozen
in that release. When the documentation site moves or removes a page, every Instance that carries the
old address shows a 404, and no fix of ours reaches it short of an Upgrade.

Before this decision the addresses were string constants scattered over Go, TypeScript, the
translations and the chart, some built by appending a path to a base (`${DOCS_URL}/guide/mcp`), one
duplicated (the upgrade guide, in `internal/infra/db` and `internal/doctor`). The console also linked
straight to Segment's and RudderStack's own guides: when either vendor moves its page, the link breaks
in every release that carries it, and only the vendor can fix it.

The site (`getsphericon/getsphericon.github.io`) is static, on GitHub Pages: no server-side
redirect, only a page that refreshes to another, which drops a `#fragment`.

## Decision

- **A Docs link is a contract.** Once a release carries an address on getsphericon.com, the site
  answers it for good, with its page or a redirect. A page is never removed or moved without one.
- **One registry.** `internal/kernel/docslinks/links.json` maps an id to a path; it is the only place a path is
  written, but for the guide of a Provider (below). Go reads it through `internal/kernel/docslinks`, the console
  through `src/utils/docs.ts`, and both expose a link by id only: the base is private, so no caller builds a
  path. The chart's `alerts.yaml` cannot read it and writes its URL out, and the check below holds it to the
  registry.
- **A language can have its own pages.** The console reads the registry as i18next's `docs` namespace in
  English. A locale adds a `docs` file with the paths of the pages the site has in that language, and
  a page it lacks falls back to the English one. English is the only locale so far, so there is no
  second file, and the check and the site's build learn to read one with the first.
- **No fragment.** A Docs link names a page, never a heading: a renamed heading breaks a fragment with
  nothing to notice it, and the site's redirects drop it anyway. A page with a table of contents is
  scrolled by the reader. Every alert of the chart links to the runbook page.
- **A Provider's guide comes from its manifest**, when it is a page under `getsphericon.com/docs/integrations/`;
  another address is not shown. In the registry, a Provider missing from it lost its guide in the console
  without a word. The integrations module checks that each guide answers, and the site keeps these pages for
  good too ([[0422-every-outside-service-that-does-not-send-is-an-integration]]).
- **A third-party page is reached through a page of ours.** The console links to our page about the integration,
  which links to the vendor's guide. When the vendor moves it, the site is fixed and every release follows. The
  links to Segment and RudderStack that v0.13.0 carries stay as they are: that release cannot be changed.
- **The project's own GitHub is linked as it is**: the help menu to its Discussions, the one address of another
  host the check lets through, and the running version to its release notes, an address the server builds. It is
  ours, not a vendor's: nobody else moves it, and GitHub redirects a repository that is renamed.
- **The check.** `mise run check:docs-links` (part of `check`) fails when a shipped source (`cmd`, `config`,
  `internal`, `src`, `locales`, `charts`; tests and generated files aside) holds a getsphericon.com address that
  is not the base followed by a registered path, when any such address has a fragment, and when the console's
  code or its translations hold a literal address of another host. The release pull request's full run adds
  `--remote`: every registered path must answer on the live site, so a release never carries a link to a page
  not yet written. Between releases `main` may link to one.
- **The site keeps them.** The site's build reads the registry of every release tag, and a fixed list
  of the paths the releases before the registry carried, and fails when one has neither a page nor a
  redirect.

## Consequences

- Moving a page of the site costs a line of `redirects` in its `astro.config.ts`, forever.
- A new link in the app is a line in `links.json` and, before the next release, a page on the site.
- An integration the console links to has a page of ours, even a short one.
- Versioned documentation (`/docs/v1.4/...`) was not chosen: it costs a copy of the site per release
  and still breaks on a third party's move.
