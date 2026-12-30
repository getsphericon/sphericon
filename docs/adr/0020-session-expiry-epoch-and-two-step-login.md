---
status: accepted
---

# Enforced session expiry, session epoch and two-step login on go-pkgz

> **Amended by [[0281-arming-marketing-email-on-a-saas-instance-turns-the-two-factor-requirement-on]]:**
> on a `saas` Instance, arming marketing email turns the Two-factor requirement on for good.

> Amended by [[0198-account-notices-for-email-and-password-changes]] for the Notices sent after
> the login address or password changes.

> **Amended by [[0147-sessions-are-golang-jwt-tokens-with-typed-claims]]:** a session is a golang-jwt
> token with typed claims, whose parser enforces the expiry on the Instance clock; go-pkgz is no
> longer a dependency. The session rules below stand.

> **Amended by [[0177-a-second-factor-reset-needs-the-right-in-every-workspace-of-the-member]]:** a
> Second factor reset by an Owner or Admin needs that right in every Workspace of the member, and
> every reset is recorded in each of their Workspaces and mailed to the User.

Site sessions are stateless JWT cookies. go-pkgz's `Parse` ignores an expired `exp` (it expects its
own middleware to refresh), and the site security handler only calls `Parse`, so the 1h token TTL
was never enforced: a stolen cookie stayed valid until the signing secret changed. We keep go-pkgz
for what it does well (JWT signing and parsing) and add: (1) `exp` enforced in the site security
handler, with one `SPHERICON_SESSION_TTL` (default 24h) for token and cookie and no refresh; (2) a
`session_epoch` on the User, written into the token when `auth.Sessions.Issue` mints it and checked
on every request; a password change or reset, an email change, enrolling or disabling a Second
factor, regenerating Recovery codes, a Second factor reset and "sign out everywhere" bump it
(tokens without an epoch are rejected once); (3) a two-step login:
the direct provider cannot see the request (no IP) or return a "second factor required" outcome,
so a thin handler replaces it, checks the password, answers with a short-lived single-use
challenge, and `/site/auth/second-factor` verifies a TOTP (`pquerna/otp`) or Recovery code before
issuing the cookie. The sequence itself (throttle, password check, gate, challenge, second step) lives in the core
`internal/login` module, which the `/site` handler and the Staff console ([[0026-operator-console-and-abuse-detector]]) both drive as adapters. The handler is the `login` operation of the `/site` contract; an ogen handler
has no response writer, so the cookie comes from one issuer (`auth.Sessions`, a go-pkgz token
service) as the operation's declared `Set-Cookie` header, not through `TokenService().Set`. `/auth/` is no longer mounted, so no second path
mints a session around the Second factor. Failed password, Second factor and Recovery code
attempts all feed the existing per-account counter of ADR 0025 (rate limiting): the Login throttle
(GLOSSARY) is that mechanism, not a new one. So do the password checks a signed-in User passes to
enroll, disable or regenerate Recovery codes (enrolling needs the password too, so a hijacked
session cannot enroll a factor of its own and sign the real User out elsewhere). Disabling the Second
factor and regenerating its Recovery codes take a current code too, so the password alone does not
replace the second step, and a wrong one feeds the same counter.

## Considered options

- **Hard lock until an admin unlocks (Cal.com, Mailchimp's 24h lock)**: rejected, it lets an
  attacker lock a victim out by failing on purpose.
- **A server-side session table**: rejected, it adds a store lookup and cleanup for a need the
  epoch covers; the User row is already read on every `/w/{id}` request.
- **Redis or in-memory counters**: rejected, a second datastore for self-hosters, and in-memory
  state is lost across restarts and instances.

## Consequences

- Revocation is all-or-nothing per User; per-device revocation would need a session table later.
- A bump logs out the acting User's other sessions too; the acting session is reissued.
- The challenge is an `authtoken` JWT (purpose `login_challenge`, 5 minutes) whose signing key is
  derived from the User's session epoch, password hash, last accepted TOTP step and count of unused
  Recovery codes. Every successful second step moves one of them, so the challenge works once
  without a store of spent challenges and holds across instances. The second step re-checks that
  binding inside its transaction with the User row locked (`SELECT … FOR NO KEY UPDATE`), so two steps
  racing on one challenge (one TOTP, one Recovery code) cannot both start a session. Only the second step resets the
  Login throttle counter: resetting it on the password step would let a password holder guess codes
  without end.
- SMS and trusted-device ("remember me") factors are deliberately absent.

## Enrollment lifecycle

The User owns a `lifecycle`/`stateless` machine projected from the sealed secret and confirmation
moment: none, pending and active. Start moves none to pending or replaces pending; Confirm moves
pending to active. Verify and Regenerate are internal transitions of active. Disable clears active;
Reset clears pending or active, and can stay at none when removing Passkeys. Closing the enrollment
form leaves its pending secret on the server.

Each Start advances a separate enrollment identity, returned with the QR and required by Confirm.
Displaying a QR does not change `session_epoch`, so it does not end sessions. The identity is never
cleared on removal: the next Start cannot reuse an earlier one. Confirm must match that identity
and atomically compare the secret, confirmation moment, enrollment identity, accepted TOTP step,
password hash and session epoch that were checked. A stale operation fails; it is never retried
against a different enrollment. This prevents a delayed Start from replacing an active factor and
a delayed Confirm from activating a replacement secret or undoing a Reset.
What is checked is also what the request was made with: a change the User asks for locks their row in
its transaction and is refused (the session ended) when the session epoch, which every change of the
password moves, has moved since the session and the proof of identity were checked.

Every operation fences the User row before changing Recovery codes. The factor move, code writes,
epoch bump and audit publication commit together. Login keeps its User row lock while checking the
challenge binding and consuming the code, including when TOTP races a Recovery code.
