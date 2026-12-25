---
status: accepted
build: done
---

# The consoles' own APIs are under `/ui` and `/ui-staff`

Amends [[0026-operator-console-and-abuse-detector]] and
[[0063-every-instance-has-a-staff-console-and-sign-up-is-always-open]] (the prefix of the Staff API
and of the job queue's UI), [[0330-every-url-follows-resource-routing]] (the contracts it names keep
their names, under new prefixes) and [[0036-paths-embedded-in-sent-mail-and-customer-sites-outlive-a-major]]
(the sign-in callback in its table).

## Context

The API of the web console was under `/site`. In this product "site" means the customer's website: the
tracker runs on it, the forms are shown on it and there is a `site` Channel. The prefix read as the API
of that website, the opposite of what it serves.

## Decisions

- **The web console's API is under `/ui`**, and the Staff console's, with the job queue's UI, under
  `/ui-staff` (`/ui-staff/jobs`). Only the URL prefixes change: the surfaces keep the names Site and
  Staff in code and in the contracts.
- **The two are siblings, not `/ui` and `/ui/staff`.** A cookie with `Path=/ui` is sent to every path
  under `/ui/`, so the Workspace console's cookies would reach the Staff API. Whatever matches one of
  the prefixes matches it with its `/`, since `/ui` begins `/ui-staff` as a string.
- **Both stay outside `/api`.** `/api` is the Bearer-token surface with CORS open to any origin. These
  two are cookie surfaces, with a CSRF check and credentials only for the allowed origins.
- **The old prefixes are not served.** The project is greenfield, so the sign-in callback moves to
  `/ui/sign-in-providers/{provider}/callback` with no old path beside it, although
  [[0036-paths-embedded-in-sent-mail-and-customer-sites-outlive-a-major]] keeps such a path for a
  Major. An application registered with a sign-in provider is given the new redirect URI.
