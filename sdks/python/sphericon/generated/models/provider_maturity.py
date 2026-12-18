from enum import Enum

class ProviderMaturity(str, Enum):
    Stable = "stable",
    Beta = "beta",
    Experimental = "experimental",
    Deprecated = "deprecated",

