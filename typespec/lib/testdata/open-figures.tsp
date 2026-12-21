import "../main.tsp";

import "../../site/transport/open-figures.tsp";

using Sphericon;

namespace Fixture;

scalar MessageCount extends int64;

model Report {
  // expect-next-line: sphericon/open-figure
  opens: int32;

  // expect-next-line: sphericon/open-figure
  clickToOpenRate: float32 | null;

  // expect-next-line: sphericon/open-figure
  machineOpenedCount: MessageCount;

  opened: OpenCount;
  openRate: OpenRate | null;
  openLimit: int32;
  openedAt: utcDateTime;
}
