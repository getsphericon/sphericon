// The Workspace's Control group (ADR 0163): a share of its Contacts that receives no marketing
// message, and the report that compares their Orders with everyone else's. /site reads and changes
// the group and reads the report; /api and MCP read the report.

import "./money.tsp";

namespace Sphericon;

/** The percentage of a Workspace's Contacts in its Control group: 1 to 20 */
@minValue(1)
@maxValue(20)
scalar ControlGroupShare extends int32;

/** One figure of a Control group period, for the Control group and for the rest of the Contacts:
 * the difference is the rest's minus the Control group's, which is what the marketing adds, with
 * its 95% confidence interval */
model ControlGroupComparison {
  /** The figure over the Contacts of the Control group */
  controlGroup: float64;

  /** The figure over every other Contact */
  rest: float64;

  /** `rest` minus `controlGroup` */
  difference: float64;

  /** The lower end of the difference's 95% confidence interval; null while either group has fewer
   * than two Contacts */
  lower: float64 | null;

  /** The upper end of the difference's 95% confidence interval; null while either group has fewer
   * than two Contacts */
  upper: float64 | null;
}

/** One period of the Control group, from when it was set until it was reset or turned off (null
 * while it runs): the Contacts of each side and their Orders over the period, read from the Order
 * Movements and never stored. A Contact counts on its side from its creation, as long as it was
 * created before the period ended. */
model ControlGroupPeriodReport {
  /** When the period began */
  startedAt: Timestamp;

  /** When it ended; null for the period that runs now */
  endedAt: Timestamp | null;

  /** The percentage of the Contacts it held back */
  share: ControlGroupShare;

  /** The Reporting currency the revenue is in; null until the first Order or an owner or admin
   * sets it, and every revenue figure is zero until then */
  reportingCurrency: CurrencyCode | null;

  /** The Contacts in the Control group */
  controlGroupContacts: int32;

  /** Every other Contact */
  restContacts: int32;

  /** Net revenue per Contact of the Orders' Movements in the period, in the minor unit of the
   * Reporting currency (cents for USD); Orders in another currency count nowhere */
  revenuePerContact: ControlGroupComparison;

  /** The share of the Contacts with at least one Order completed in the period, 0 to 1 */
  orderingShare: ControlGroupComparison;

  /** Orders completed in the period per Contact */
  ordersPerContact: ControlGroupComparison;
}

/** The Control group report (ADR 0163): every period, the one that runs first, then the earlier
 * ones newest first. Credited revenue (ADR 0064) is a figure of its own and is not compared here:
 * the comparison measures what the marketing adds beyond the Orders that would come anyway. */
@example(#{
  periods: #[
    #{
      startedAt: "2026-02-01T00:00:00Z",
      endedAt: null,
      share: 10,
      reportingCurrency: "USD",
      controlGroupContacts: 120,
      restContacts: 1080,
      revenuePerContact: #{
        controlGroup: 1250.0,
        rest: 1820.0,
        difference: 570.0,
        lower: 110.0,
        upper: 1030.0,
      },
      orderingShare: #{
        controlGroup: 0.12,
        rest: 0.18,
        difference: 0.06,
        lower: 0.01,
        upper: 0.11,
      },
      ordersPerContact: #{
        controlGroup: 0.15,
        rest: 0.24,
        difference: 0.09,
        lower: 0.02,
        upper: 0.16,
      },
    }
  ],
})
model ControlGroupReport {
  /** The periods; empty while the Control group was never turned on */
  periods: ControlGroupPeriodReport[];
}
