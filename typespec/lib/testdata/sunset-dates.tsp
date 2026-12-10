// @sunset refuses a day it cannot read and a sunset that does not come after the deprecation. A
// fixture of its own: the compiler checks the contract as a whole only once no decorator refused.
import "../main.tsp";

using Sphericon;

namespace Fixture;

#deprecated "Gone soon"
// expect-next-line: sphericon/sunset-date
@sunset(#{ deprecated: "2027-1-15", sunset: "2027-07-01" })
op badDeprecationDate(): void;

#deprecated "Gone soon"
// expect-next-line: sphericon/sunset-date
@sunset(#{ deprecated: "2027-01-15", sunset: "2027-02-30" })
op impossibleSunset(): void;

#deprecated "Gone soon"
// expect-next-line: sphericon/sunset-order
@sunset(#{ deprecated: "2027-07-01", sunset: "2027-07-01" })
op sunsetNotAfter(): void;

#deprecated "Gone soon"
// expect-next-line: sphericon/sunset-date
@sunset(#{ deprecated: "2027-01-15", sunset: "2027-13-01" })
op noSuchMonth(): void;
