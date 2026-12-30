# Enforced session expiry, a session epoch and a two-step login

A site session is a stateless JWT cookie. The library that first signed it ignored an expired `exp` when it
parsed one, so the token's lifetime was never enforced: a stolen cookie stayed valid until the signing secret
changed. This ADR says when a session ends and how a login with a
Second factor runs. The token itself, with its typed claims, is
[[0147-sessions-are-golang-jwt-tokens-with-typed-claims]].

## Decisions

- **The expiry is enforced.** One `SPHERICON_SESSION_TTL` (default 24h) sets the life of the token and of the
  cookie, with no refresh. The parser refuses an expired token, on the Instance clock.
- **A `session_epoch` on the User ends sessions early.** It is written into the token when it is minted and
  checked on every request. A password change or reset, an email change, enrolling or disabling a Second
  factor, regenerating Recovery codes, a Second factor reset and "sign out everywhere" bump it.
- **The login has two steps.** The first checks the password. With a Second factor it answers with a
  short-lived single-use challenge, and the second step verifies a TOTP or a Recovery code before it issues the
  cookie. The sequence (throttle, password check, gate, challenge, second step) lives in one core module, which
  the site and the Staff console ([[0026-operator-console-and-abuse-detector]]) both drive as adapters. The
  cookie comes from one issuer, `auth.Sessions`, so no second path mints a session around the Second factor.
- **One throttle counts every failure.** Failed password, Second factor and Recovery code attempts all feed
  the per-account counter of [[0025-rate-limiting-hybrid-store-workspace-key]]: the Login throttle (GLOSSARY)
  is that mechanism, not a new one. So do the password checks a signed-in User passes to enroll or disable a
  Second factor or to regenerate Recovery codes.
- **Enrolling asks for a proof of identity too**, so a hijacked session cannot enroll a factor of its own and
  sign the real User out elsewhere. The proof is the password, or a fresh provider login or Passkey check
  ([[0048-sign-in-providers-prove-an-email-and-replace-only-the-password]],
  [[0052-a-passkey-replaces-the-password-and-the-second-factor]]). Disabling the Second factor and regenerating
  its Recovery codes take a current code as well, so the proof alone does not replace the second step, and a
  wrong code feeds the same counter.
- **A Second factor reset by an Owner or Admin needs that right in every Workspace of the member.** Every reset
  is recorded in each of those Workspaces and mailed to the User
  ([[0177-a-second-factor-reset-needs-the-right-in-every-workspace-of-the-member]]).
- **The Two-factor requirement is a Workspace's choice**, except on a `saas` Instance, where arming marketing
  email turns it on for good
  ([[0281-arming-marketing-email-on-a-saas-instance-turns-the-two-factor-requirement-on]]).
- **A change of the login address or the password is told by a Notice**
  ([[0198-account-notices-for-email-and-password-changes]]).

## Considered options

- **The session tokens of go-pkgz/auth.** We did this and dropped it: of a library built around its middleware
  and providers the app used one service, and worked around it at every read of a session.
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
