from enum import Enum

class ProviderLimitWarning(str, Enum):
    Unlimited = "unlimited",
    ProviderQuotaUnavailable = "providerQuotaUnavailable",
    ProviderStopped = "providerStopped",
    ProviderProbation = "providerProbation",
    ProviderSandbox = "providerSandbox",

