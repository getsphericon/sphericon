# Contact intake refuses a new address at a domain without mail

A list brought from an earlier system is the one way unchecked addresses enter an audience in bulk:
a form's address is proven by its Confirmation, an address typed by a member is one at a time. So
the Contact intake (`POST /contacts/batch`, ADR 0022) checks each row's email address before the
row is stored, and so does the run of a CSV import; its preview checks the sample rows only
([[0138-contacts-come-in-by-a-mapped-csv-import-and-leave-by-a-streamed-csv-export]]).

**Refused:** a row that brings an address new to the Workspace at a domain that cannot receive
mail. DNS says so definitely: the domain does not exist (NXDOMAIN), it has neither an MX record nor
an address record that serves as its implicit MX (RFC 5321 section 5.1), or it publishes a null MX
(RFC 7505). The row fails with `ErrEmailDomainNoMail`; the others go on.

**Accepted with a warning:** an address at a disposable mailbox provider, or an address of a role
rather than a person (`info@`, `sales@`). Both are real mailboxes: in B2B a role address is often the
one the customer has. The row is stored and its result carries `disposable_email` or `role_email`.

**Accepted with a suggestion:** an address whose domain looks like a typo of a big mailbox domain, on
every intake path ([[0238-contact-intake-suggests-a-likely-typo-of-a-big-mailbox-domain]]).

**Accepted silently:** a domain DNS gives no definite answer for (a timeout, SERVFAIL, the lookup
budget spent). Nothing proves it wrong, and a resolver's outage must not empty an import.

**An On-site form refuses every such address**, one a Contact holds included. Its visitor is
anonymous, and an answer that differed for a held address would tell them whom the Workspace has.

**A live Event leaves such an address out** and makes its new Contact by the other alias keys: what happened
is recorded, and only an Event with no other key is refused. An address a member adds by hand is not checked
([[0396-an-event-names-its-person-by-any-alias-key-and-claims-someone-new]]).

## How

- The domains are read once per batch, outside every row's transaction: one lookup per distinct
  domain, at most 16 at a time and 5 seconds for all of them, so a row's transaction never waits
  on DNS.
- The DNS is the host's resolver, not `SPHERICON_DNS_ADDR`: that server publishes only the
  Instance's own proof records (Sending and Join domains), and in the development stack it answers
  NXDOMAIN to everything else.
- The disposable and role lists come from `github.com/AfterShip/email-verifier`, generated into the code; the
  binary does not link the library, whose start-up copies the whole disposable list into memory on every run.
  Its other checks are not used: its MX check takes no context and knows neither the implicit nor the null MX,
  its SMTP probe would connect to the recipient's server from the Instance, and its list auto-update would fetch
  from the internet. Nothing of it touches the network.
- The e2e suite and the test harness give their addresses' domains a mail exchanger, as those are at no
  real domain. The suite does it in a DNS server of its own, not through an app option
  ([[0193-the-end-to-end-suite-sets-up-its-environment-the-app-knows-no-suite]]).

## Consequences

- **An import stays repeatable.** An address a Contact already holds is past the check, so sending
  the same row again updates the Contact whatever DNS answers now.
- **A self-hoster's resolver decides.** An Instance whose resolver answers NXDOMAIN for names
  outside its own network refuses every new address. There is no switch to turn the check off;
  one is added when such an Instance appears.
- The disposable list ages with the library's release; it is refreshed by upgrading the dependency and
  generating the lists again.
