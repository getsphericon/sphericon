# Complaints of new form sign-ups that count for less

The Abuse detector counts every complaint alike. One from a person who signed up through an On-site form a few days
ago weighs as much as any other, also when it may have been a bot that typed the address.

## Why this is out of scope

The idea is to spare an honest sender: a bot types strangers' addresses into a form, they complain, and the Workspace
is frozen for something its owner did not do. An excuse for such complaints would do more harm than that:

- **It is a way around the detector.** A bad list sent through the sender's own form would be excused as well, and
  that sender is the one the freeze exists for.
- **It does not undo the harm.** A Mailbox provider counts the complaint whoever typed the address, and the Sending
  domain loses its reputation all the same.

The defence belongs where the address comes in. A form has a proof-of-work, a honeypot, a minimum fill time and a cap
on the Confirmations one address receives (ADR 0088, ADR 0315). A Workspace with the verified address rule on sends no
marketing email to an address nobody verified (ADR 0428). A Staff member can lift a freeze, or exempt the Workspace.

Revisit when Staff lift a freeze that a bot in a form caused.

## Prior requests

- ADR 0273, "Considered options", which first left the idea until On-site forms were built.
