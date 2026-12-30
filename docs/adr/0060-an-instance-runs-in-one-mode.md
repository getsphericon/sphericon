# An Instance runs in one Mode, and the Mode, not a flag, decides what differs

The same binary is run as a self-hosted Instance and as the SaaS, and the two had drifted apart as a
set of independent switches (sign-up, its survey, email verification, Telemetry, the Release
check), each of which a deployment had to set the same way every time. A **Mode**, `selfhosted` or
`saas`, now names the deployment, and everything that differs between the two follows from it;
the switches are gone. `SPHERICON_MODE` selects it at start, empty means `selfhosted`, and any
other value stops the start.

## Decisions

- **The Mode is not a license.** The Enterprise features stay behind the License key
  ([[0014-open-core-boundary]]); `saas` unlocks none of them, so setting it on a self-hosted
  Instance gains nothing. The two are independent, and `saas` refuses to start without an Edition that grants
  the `staff` feature. So the program of this repository, which is the core, runs `saas` in a development
  build alone ([[0400-an-edition-is-a-module-outside-this-repository]]).
- **The Mode is read at start.** No build tag and no second image makes the difference: the Mode is
  configuration, like the License key.
- **`saas`** opens sign-up by default, asks the Sign-up survey, requires email verification, sends no
  Telemetry report and makes no Release check.
- **`selfhosted`** closes sign-up by default. In both Modes a Staff member turns the switch either way, and
  sign-up is open while the Instance has no User
  ([[0237-sign-up-follows-the-mode-and-a-bot-check-guards-what-anyone-can-trigger]]). Email
  verification is not required there ([[0030-email-verification-gates-access]]). There is
  no Sign-up survey. The Release check is on by default. The Telemetry report is configurable in
  the Staff console. `SPHERICON_DO_NOT_TRACK=1` switches off both the automatic Release check and the
  Telemetry report ([[0032-instance-telemetry-report-and-release-check]]).
- **The Staff console is on every Instance, in both Modes**
  ([[0063-every-instance-has-a-staff-console-and-sign-up-is-always-open]]). Its sections across Workspaces, the
  Audit log and its retention depend on the License key alone.
- **Production is the default of `SPHERICON_ENV`**: an empty one is production, not development
  ([[0172-the-configuration-is-the-process-environment-read-by-one-library]]).
- **The Mode is not in the API or the UI of a production Instance.** The client already reads
  capabilities (a locked Telemetry setting, `signup_closed`, a 404 on the Staff routes), and the word
  `saas` stays out of the open app's contracts. Self-hosters' own metrics (Prometheus,
  VictoriaMetrics, OpenTelemetry) do not depend on the Mode.
- **A development build of the core runs `saas` with no License key**: it has the `staff` feature the Mode
  needs and nothing else, and the dev stack (`mise run dev`) runs in `saas` by default. It does so only outside
  a release build (`Config.IsDevBuild`: a development or test env and not `buildinfo.IsRelease`): the env
  alone would let a self-hoster run a release in `saas` with one variable.

## Considered Options

- **Keep the switches and add a Mode that sets their defaults**: an explicit variable would still
  win, so a deployment could be half one and half the other, and the switches stay to be documented
  and tested; rejected.
- **A build-time edition**: a second artifact to ship and test, against "one binary for everyone"
  ([[0014-open-core-boundary]]); rejected.
- **A Mode that grants the Enterprise features**: it is the "one entitlement" ADR 0014 rejects, and
  it would hand every self-hoster the Enterprise features for one variable; rejected.
- **The Mode alone decides sign-up, with no switch.** We did this and dropped it: a Staff member needs to close
  sign-up during an attack without a redeploy
  ([[0237-sign-up-follows-the-mode-and-a-bot-check-guards-what-anyone-can-trigger]]).
- **`saas` refuses a start for want of what only a deployment gives** (the Staff member secret, the internal
  listener address and the like). We did this and dropped it
  ([[0172-the-configuration-is-the-process-environment-read-by-one-library]]).

## Consequences

- `SPHERICON_SIGNUP_SURVEY`, `SPHERICON_REQUIRE_EMAIL_VERIFICATION`, `SPHERICON_TELEMETRY` and
  `SPHERICON_RELEASE_CHECK` are gone, with no fallback.
- The test harness defaults to `saas`, since its test Edition grants the `staff` feature and the existing
  tests exercise the gates the SaaS has on (verification, the Sign-up survey, open sign-up); a test
  of `selfhosted` sets the Mode (`testhelper.WithMode`). The end-to-end suite runs `saas` too, with
  the same grant.
