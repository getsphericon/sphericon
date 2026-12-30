# A test send falls back to the System sender while a Workspace has no verified Sending domain

ADR 0010 makes a verified Sending domain the only way to send and ADR 0015 puts the Test send behind that gate,
so a new Workspace cannot see one email until its DNS has propagated, which no one in sphericon controls. Resend
lets a new account send from a shared test address to its owner first, and Loops makes the domain step one and
the user waits. We take the first: while a Workspace has no verified Sending domain, a Test send goes from the
System sender (the Instance's own `SPHERICON_SYSTEM_EMAIL_*` sender, the one that sends verification and reset
mail), and only to the address of the User who asks (a Verified User, ADR 0030). With a verified domain the Test
send is the ordinary one, through the Workspace's own Sender and domain. Nothing else changes: Broadcast,
Automation and Transactional still need a verified domain, and the gate stays one place in Outbound send.

The Send route of the Broadcast's Sender, its own or else the Channel's default, decides whether the System
sender stands in:

- **It does while the route delivers outside, or the Workspace has no default Sender.**
- **Through a Test inbox**, which sends nothing outside, the Test send goes through that Sender and is captured
  ([[0058-a-test-inbox-is-a-provider-the-send-path-does-not-know]]).
- **A named Sender that cannot send gets no System sender**: the Test send is held, as a real send is.

The System sender is not DKIM-signed by sphericon (platform mail has no workspace Sending domain to sign with);
it authenticates through its provider, as the SaaS's SES identity does. So this Test send does not come from the
address the Workspace will send from: its result names the sender that made it, and the editor explains the
System sender's From when it was used. Its content is the marketing send's
([[0256-a-test-send-and-the-preview-show-the-real-mail]]).

## Considered options

- **Keep the gate on Test send (ADR 0015 as written).** No exception, but the first email waits on DNS
  and the Setup checklist cannot show the product working before it.
- **Let any From through for a Test send.** Breaks "From is a verified Sending domain plus a local
  part", so a Workspace could put a domain it does not own in the From.
- **Seed a trusted dev domain.** Fixes local sending only, not a real Workspace.

## Consequences

- A Test send from a Workspace with no verified domain needs no Sender: setting one up gates sending to
  Contacts, not seeing a mail.
- It is a new way for a Workspace to cause mail from the platform's own domain, so it is capped per User and per
  Workspace (the spec sets the numbers), not by a Provider limit (ADR 0023). A suspended Workspace still sends
  nothing, test or not (ADR 0015).
- An Instance with no outbound mail has no System sender, so there the Test send is refused with
  that reason, never silently dropped.
