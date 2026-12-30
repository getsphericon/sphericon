# Email verification gates access

A Sign-up takes a name, an email and a password. Where the gate is on, it creates an Unverified User that
cannot log in and owns no Workspace until its email is proven by a link sent to it. This closes account
pre-hijacking: an attacker who signs up with a victim's address first (and knows its password) is never
attached to the Workspaces the victim is later invited to.

## Decisions

- **The Mode decides the gate** ([[0060-an-instance-runs-in-one-mode]]): it is on in `saas` and off in
  `selfhosted`, where a Sign-up yields a Verified User at once. It is never inferred from whether SMTP is
  configured, because a mail misconfiguration must not silently disable the protection.
- **The password given at Sign-up is trusted only in a Sign-up browser**, one that holds a cookie standing for
  that password. A link opened there keeps the password and starts the session. Any other browser (the mail
  opened on a phone, a forwarded link, an attacker who signed up with someone else's address) gets a page that
  sets a new password, and the password from the form is discarded; setting it starts the session too. So a
  password set before the address is proven never becomes live unless the one who proved the address knows it.
  The completion lands only while the stored password is still the one the link was checked against, compared
  under the User's row lock.
- **The cookie's value is derived from the stored password hash**, with a key of the Instance. The Sign-up sets
  it, and so does a sign-in with the right password of an Unverified User. The link carries nothing of the
  browser, so any link that works may be opened in any Sign-up browser
  ([[0358-a-sign-up-browser-stands-for-the-password-entered-in-it]]).
- **The cookie is httpOnly and `SameSite=Strict`**, and its Path is `/ui`: the operations that set it and those
  that read it share no narrower one. The browser does not send it on the cross-site click from the mail, but
  sends it on the SPA's later same-site verify request, which is the one that is compared. Verify cannot clear
  it (the answer has one `Set-Cookie`, the session's), so it stays until its lifetime, the link's, ends.
- **An Invitation and a password reset set the password at their link too.** An Invitation to an address with a
  Verified User needs that User's own session (its email equal to the Invitation's). An Invitation to an
  address with an Unverified User is treated like one to a new address: the invitee sets name and password, and
  the earlier password is discarded (this wins over keeping it). The Invitation link makes the User Verified
  but proves no address, since the inviter holds it too
  ([[0158-an-invitation-link-verifies-an-address-but-proves-nothing]]).
- **A repeated Sign-up of an Unverified address replaces its password**; earlier mails stop working (their token
  is bound to the earlier hash). It waits its turn like a request for another link
  ([[0223-sign-up-shows-when-verification-mail-can-be-requested-again]]). A Sign-up of a Verified address stores
  nothing but still hashes the password, so the answer's timing does not say the address is taken (ADR 0031).
  Two Sign-ups of one new address can race, and the loser then replaces the winner's password, as a repeated
  Sign-up does, and the winner's link stops working.
- **Unverified Users hold their address until pruned**: a daily job deletes those with no Membership after 7
  days, which no variable changes ([[0392-a-variable-is-for-what-an-operator-knows-better-than-the-product]]).
  A pending Invitation to a pruned address is untouched; accepting it follows the new-address path.

## Considered options

- **Password only on the link** (the first version of this ADR): closes pre-hijacking outright,
  but asks a person who just filled in a form to choose a password again and then sign in; rejected
  as too harsh.
- **Password in the form, kept whoever opens the link**: an attacker who signs up with a victim's
  address with a password of their own owns the account the moment the victim follows the mail;
  rejected, the Sign-up browser check is what keeps it safe.
- **A random value in the cookie, its hash in the link.** We did this and dropped it: the value said where a
  Sign-up happened, not which password is stored, so a person who signed up on one device and opened the link
  on another, where they had just entered the right password, was asked to choose one again.
- **A variable that turns the gate off** (`SPHERICON_REQUIRE_EMAIL_VERIFICATION`). We did this and dropped it: a
  deployment set by independent switches could be half a self-hosted Instance and half a SaaS.
- **Soft verification** (log in at once, verify within N days, as GitLab's "Soft" mode): leaves
  the window the attack uses; rejected.
- **Reset the password only inside `AcceptInvitation`**: closes the invitation path but leaves
  the unverified account able to log in and act, and every future path that attaches a
  Membership or Workspace to a User would need the same care; kept only as defence in depth.
- **Gate off whenever SMTP is unset**: breaks silently on a misconfigured mail server; rejected.

## Consequences

- Verifying signs the User in, from either page; no Unverified User or Second factor stands in the way, as a
  new User has none. The person then names their Organization, which is made with its first Workspace
  ([[0411-every-workspace-belongs-to-an-organization]]).
