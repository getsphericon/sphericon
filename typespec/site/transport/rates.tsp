// A rate of the Sending domains' reputation: /site and /api show the same.

namespace Sphericon;

/** A rate as the (numerator, denominator, rate) triple (ADR 0011). The rate is null when it is
 * undefined: when the denominator is zero, and for the Complaint rate while its denominator is
 * under the volume floor (ADR 0185). An undefined rate is never reported as 0; the counts always
 * show. */
model RateTriple {
  /** Events counted against the rate */
  numerator: int32;

  /** The population the rate is over */
  denominator: int32;

  /** numerator / denominator, null when the rate is undefined, never reported as 0 */
  rate: float64 | null;
}
