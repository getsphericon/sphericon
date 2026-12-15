---
status: accepted
build: [2826, 2827]
---

# Mail to a public SMTP host is always encrypted

## Context

The SMTP sender uses STARTTLS when the server offers it and sends in clear when it does not. The fallback
is there for local relays such as Mailpit. It also holds for a public host, where a relay without TLS, or
someone on the path who strips the offer, gets the message in clear and nobody is told. The password is
safe: the mail library refuses to authenticate over an unencrypted connection. So the exposure is the
content of mail sent through a public relay that asks for no password.

The library's own default is mandatory TLS. Gmail requires TLS of those who send to it.

Port 465 is among the ports a public host may use. It expects TLS from the first byte, and the sender
never turns that on, so it opens a plain connection there and waits for a greeting that does not come.

## Decisions

- **To a public address TLS is mandatory.** A server that does not offer STARTTLS is a failed connection
  with a message that says so, never a send in clear.
- **To a loopback or private address it stays opportunistic.** The address dialled decides, not the name.
  Such a host is reachable only where the Instance allows it.
- **Port 465 uses implicit TLS**, the others STARTTLS.
- **No setting turns it off**, on an Integration or an Instance.
- **The System sender and the doctor's check follow the same rule**, so the check reports what a send would
  meet.

## Considered options

- **Mandatory everywhere.** Mailpit and a relay on the same machine or network offer no TLS.
- **A per-Integration switch.** It would be turned off to make an error go away.

## Consequences

- An SMTP Integration with a public relay that has neither a password nor TLS stops sending. The release
  notes say so.
- The certificate is checked against the host's name, as the library does by default. A public relay with
  a self-signed certificate already fails today when it offers STARTTLS.
