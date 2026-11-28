---
status: accepted
build: done
---

# The end-to-end suite sets up its environment; the app knows no suite

ADR 0024 let the suite take Sending domain verification off DNS through an app option,
`app.WithE2EDNS`, refused outside an `e2e` environment of its own. The option swapped two seams of
the container: the TXT lookup answered each proof record from the database (`internal/infra/devdns`
over a `DevRecords` source in `sendingdomains` and `joindomains`), and the Contact intake's DNS gave
every domain a mail exchanger (ADR 0117). The application thus carried a branch, a guard and a
profile for one test suite, two domain modules kept raw-client code only it read, and the suite never
exercised what an Owner does: publish the record the product shows, then verify.

## Decisions

- **The application has no code, option or environment for the suite.** `app.WithE2EDNS`,
  `app.ErrE2EOnly`, `config.EnvE2E`, `internal/infra/devdns` and both `DevRecords` are gone. The
  suite runs as `SPHERICON_ENV=test`, which trusts the development License key as the Go tests do;
  the contract server (`check:contract`) runs as `production`, set explicitly over the checkout's
  `development`.
- **The suite runs its own DNS server and points the process's resolver at it.** The application runs
  in the test process (ADR 0024), so the harness starts an in-process server
  (`github.com/foxcpp/go-mockdns`) and patches `net.DefaultResolver` to dial it. Every lookup of the
  Instance that goes to the host's resolver (the proof records, with `SPHERICON_DNS_ADDR` unset, and
  the Contact intake's mail exchangers) reaches it. No host setting changes: nothing under `/etc`,
  no variable.
- **A scenario publishes what the product shows.** Adding a Sending domain publishes the DKIM and DMARC
  records the API returns for it, and adding a Join domain the TXT record the settings show, before
  the verification. The domains the suite's addresses are at get a mail exchanger at boot.

## Consequences

- A verification that the product's own records do not satisfy fails the suite.
- Two Workspaces claiming one Join domain no longer both verify in the suite: only the published token
  does, as in production.
- Amends the "Sending domain verification uses a harness-only DNS lookup" decision of ADR 0024 and the
  e2e note of ADR 0117. The Go test harness keeps its own seams (`testhelper.WithTXTLookup`,
  `testhelper.WithMailResolver`), which override the container in-process and touch no production code.
