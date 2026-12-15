from enum import Enum

class ComparisonStatus(str, Enum):
    Collecting = "collecting",
    Significant = "significant",
    Not_significant = "not_significant",

