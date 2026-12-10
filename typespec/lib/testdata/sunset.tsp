// @sunset: a deprecated operation names the day it was deprecated and the day it goes, and only a
// deprecated one does (ADR 0222).
import "../main.tsp";

using Sphericon;

namespace Fixture;

#deprecated "Read the Contact's Tags instead"
@sunset(#{ deprecated: "2027-01-15", sunset: "2027-07-01" })
op retiring(): void;

op current(): void;

// expect-next-line: sphericon/sunset-not-deprecated
@sunset(#{ deprecated: "2027-01-15", sunset: "2027-07-01" })
op notDeprecated(): void;

// expect-next-line: sphericon/deprecated-without-sunset
#deprecated "Gone soon"
op withoutSunset(): void;
