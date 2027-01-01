---
build: done
---

# No suite drives the API of the whole app

A Go suite (`e2e/`) booted the whole app and drove it through the public API, with Mailpit at the other end, in
48 scenarios. Nearly all of them repeated what faster tests check over the same container, and each ran after the
merge, so it named a broken change late. No person's path was walked either: nothing in it opened a page.

## Decisions

- **What the API does is tested over the container** the wiring builds ([[0196-a-test-runs-over-the-program-the-wiring-builds]]),
  the job workers included: a test works the queued jobs and reads the message, the call or the row.
- **A few tests of the started app stay in `internal/app`**, for what only a running process has: its listeners, its
  workers over commits of their own and the SMTP relay it dials.
- **A path of a person through the app is a journey in a browser** (`journeys/`), and there are few. Their people and data
  are made through the pages, not taken from the fixtures: they run on a database the test harness does not roll back.
- **What leaves the app is tested as delivered.** A link, a header or a hook's body is taken from the message or the
  call its recipient gets and used as the recipient uses it: a link is followed, a signature is checked with the
  secret the app shows. A test does not rebuild it with the server's own helpers, which would agree with a broken one.
- **The app has no code, option or environment for a suite.**

## Considered options

- **The suite over the public API.** We did this and dropped it: two suites checked one behavior, and the slower one
  kept a database, a DNS server, a mail server and a CI job of its own.
- **An app option that took domain verification off DNS for a suite.** We did this and dropped it: the app carried a
  branch for one suite, and nothing published the record the product shows and then verified it.
- **More journeys in place of the scenarios.** A browser run is the slowest and the least exact about what broke, so
  it is kept for what no cheaper test can fail for.

## Consequences

- Some combinations are checked only in their parts, such as an Automation's email through a provider executor in a
  process of its own.
