---
status: accepted
build: [1804]
---

# Account Notices for email and password changes

Amends [[0176-linking-a-sign-in-provider-asks-for-a-fresh-proof-and-tells-the-owner]] and
[[0020-session-expiry-epoch-and-two-step-login]].

> **Amended by [[0382-a-new-personal-token-or-agent-connection-takes-a-fresh-proof-and-tells-the-owner]]:**
> a password reset publishes `user.password_changed` too, and its Notice says that Personal tokens
> and Agent connections stay, when the User holds any.

Changing the login address moves the account's password recovery channel. The old mailbox needs
a way to report and undo an unauthorized move even if the address has since changed again.

- Confirming a change publishes `user.email_changed` in the transaction that changes the User.
  Notice delivery addresses the Notice to the old mailbox and tells it that every session ended.
  The local part and domain of the new address each contribute only their first character and a
  fixed run of asterisks. The top-level domain remains visible.
- Only a previously proven mailbox receives a recovery link. With email verification disabled,
  a Verified User may have entered an address they never controlled (ADR 0170). That mailbox
  receives the Notice and instructions to contact the administrator.
- The recovery link lasts fourteen days from issuance, like the Linked identity notice's link. A later email
  change, password change or session revocation leaves it usable. Redeeming it once restores
  the old address as Verified, ends every session and removes the password. The page offers
  password reset at the restored address. Recovery also invalidates links for subsequent
  changes so those mailboxes cannot undo the recovery. A taken address gives the same refusal as a used,
  expired or forged link.
- Recovery also drops the ways into the account added since the change was confirmed, in the same
  transaction, as whoever made the change could have added them: Linked identities, Passkeys, a
  Second factor confirmed since with its Recovery codes (else the Recovery codes generated since),
  and the Personal tokens and Agent connections in every Workspace of the User, with every pending
  authorization code. What the account had before the change stays. The time of the change is the
  recovery's own creation.
- Changing a password in the profile publishes `user.password_changed` in the same transaction.
  Notice delivery tells the account's address that the other sessions ended and advises anyone
  who did not make the change to reset the password and contact the administrator. The account
  retains its recovery channel, so the ordinary password reset serves this case.
