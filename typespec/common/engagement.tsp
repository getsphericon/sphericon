// What a Broadcast's or an Automation's messages earned and how their links were clicked: /site
// and /api show the same.

namespace Sphericon;

/** The Orders credited to one Broadcast or Automation and the net revenue of their Movements
 * (ADR 0064), in the Reporting currency, read from the Movements and never stored: a refund
 * lowers `amount` on its own day. Orders in another currency are counted in neither field. */
model MessageRevenue {
  /** The Reporting currency, null until the first order or an owner or admin sets it; every figure is zero until then */
  reportingCurrency: CurrencyCode | null;

  /** Orders completed that are credited to it, in the Reporting currency */
  orders: int32;

  /** Net revenue of those Orders, in the minor unit of the Reporting currency (cents for USD) */
  amount: int64;
}

/** Revenue per recipient (ADR 0191): the attributed revenue of a set of messages over its tracked
 * messages, in the Reporting currency. A message sent untracked, or whose tracking was withdrawn
 * since, counts on neither side, and an Order in another currency in no sum. A credit of a message
 * whose tracking the Workspace's default withdrew stays in the attributed revenue
 * (`MessageRevenue`) but not in `amount`, so `amount` equals the attributed revenue only while no
 * withdrawn message holds a credit, and is never above it. It is revenue per tracked message, not
 * per Contact: a Contact who received two messages counts twice. */
model RevenuePerRecipient {
  /** The Reporting currency, null until the first order or an owner or admin sets it */
  reportingCurrency: CurrencyCode | null;

  /** Net revenue of the Orders credited to clicks of the tracked messages, refunds included, in the minor unit of the Reporting currency */
  amount: int64;

  /** The messages that went out tracked and whose tracking was not withdrawn since, the denominator */
  trackedMessages: int32;

  /** `amount` over `trackedMessages`, in the minor unit of the Reporting currency, unrounded; null with no Reporting currency or no tracked message */
  value: float64 | null;

  /** When the Attribution window of the last tracked message closes, with the window in force now: until then an Order can still be credited and the figure still accrues. Null when no message is tracked. */
  creditClosesAt: Timestamp | null;
}

/** How often one link of a broadcast's or an automation's emails was clicked */
model LinkClicks {
  /** The link's destination URL */
  url: string;

  /** Clicks recorded on it, every click counted (not unique per contact); bounded by Event retention */
  clicks: int32;
}
