from enum import Enum

class ProviderLimitSource(str, Enum):
    Manual = "manual",
    Provider = "provider",

