---
status: accepted
build: [3186]
---

# A library another repository uses is a module of its own under libs

> Amends [[0304-libraries-live-beside-the-application-in-one-module]], which keeps libraries in the root
> Go module and names a separate module as the way out when consumers need independent versions.

## Context

The WhatsApp Channel needs a client for Meta's Cloud API. No maintained Go library covers what the
Channel sends (the marketing endpoint, business-scoped user ids), so the project writes its own. Its
consumer is the Meta adapter in `getsphericon/integrations`, which this repository already requires. A
package in the root module would make `integrations` require the whole application module, and every
update of either would take two steps of pseudo-versions.

A library is external to the application and to the adapters: it may move to a repository of its own.

## Decision

- **A library that another repository uses is its own Go module under `libs/<name>`.** The WhatsApp
  Cloud API client is the first: `libs/whatsapp`.
- **Every rule of ADR 0304 still applies to it**: a named component in `easement.yml`, no application
  imports, tests through its public interface.
- **It speaks the Provider's language only.** No term of this glossary enters it; translating its
  results into the app's is the adapter's work. Retries, rate limits and Deferral stay the app's.
- A library only this repository uses stays in the root module.

## Considered options

- **A package inside `integrations`.** It ties a library to one consumer.
- **The root module.** A cycle of module requirements between the two repositories.
- **A repository of its own now.** One more clone and release cycle before a second consumer exists.

## Consequences

`integrations` requires `github.com/getsphericon/sphericon/libs/whatsapp` alone. Moving the library to
its own repository later changes its module path and nothing else.
