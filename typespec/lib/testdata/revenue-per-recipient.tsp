// A property whose camel-case words hold `per` then `recipient` is a Revenue per recipient (ADR
// 0191): it is the one model, or the model or null, and anything else is refused.
import "../main.tsp";

import "../../site/transport/scalars.tsp";
import "../../site/transport/money.tsp";
import "../../site/transport/engagement.tsp";

using Sphericon;

namespace Fixture;

scalar MinorUnits extends float64;

model Report {
  // expect-next-line: sphericon/revenue-per-recipient
  revenuePerRecipient: float64;

  // expect-next-line: sphericon/revenue-per-recipient
  ordersPerRecipient: int32 | null;

  // expect-next-line: sphericon/revenue-per-recipient
  perRecipientRevenue: MinorUnits;

  // expect-next-line: sphericon/revenue-per-recipient
  averagePerRecipient: MessageRevenue;

  previousRevenuePerRecipient: RevenuePerRecipient;
  stepRevenuePerRecipient: RevenuePerRecipient | null;
  perRecipient: RevenuePerRecipient;
  superRecipient: float64;
  perRecipe: float64;
  hyperRecipient: float64;
}
