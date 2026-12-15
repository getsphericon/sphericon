// The figures of email split by Mailbox provider (ADR 0185): a Broadcast's report on /site and /api
// and the Workspace's deliverability analytics show the same rows.

import "./rates.tsp";

namespace Sphericon;

/** Who runs a recipient domain's mail, read from where its mail goes (its MX hosts), whatever the
 * domain's name (ADR 0185) */
enum MailboxProvider {
  /** Gmail and Google Workspace */
  gmail,

  /** Microsoft's consumer mail: Outlook.com, Hotmail, Live */
  microsoft_consumer,

  /** Microsoft 365's business tenants */
  microsoft_365,

  /** The Yahoo family: Yahoo, AOL and the domains Yahoo hosts */
  yahoo,

  /** Apple iCloud */
  icloud,

  /** Any other mail host */
  other,
}

/**
 * The figures of the email messages sent to one Mailbox provider's domains (ADR 0185), each rate
 * beside its denominator as a (numerator, denominator, rate) triple, with no volume floor: a small
 * row reads as small. Display only: no limit reads a row. The provider is read when the figures
 * are read, from where the recipient domain's mail goes, so a domain not yet looked up is in the
 * row of its own until it is.
 */
model MailboxProviderFigures {
  /** The Mailbox provider; null on the row of the domains not yet looked up (and of the messages whose address an Erasure cleared) */
  provider: MailboxProvider | null;

  /** Messages the provider reported delivered over the messages sent */
  delivered: RateTriple;

  /** Messages the provider reported bounced, hard, soft or a Sender rejection, over the messages sent */
  bounced: RateTriple;

  /** Tracked messages a person clicked, over the tracked messages sent (ADR 0120), as the click rate counts them */
  clicked: RateTriple;

  /** Messages a recipient complained about, whatever the provider */
  complainedCount: int32;

  /** Messages handed to the provider whose answer never came (ADR 0245), beside the ones sent: in no rate, as no delivery or bounce of them is known */
  unconfirmedCount: int32;

  /** Complaints over delivered messages; null on the row of a provider that reports no complaints (only Microsoft's consumer mail and the Yahoo family do), and on the row of the domains not yet looked up, never 0 */
  complaintRate: RateTriple | null;
}
