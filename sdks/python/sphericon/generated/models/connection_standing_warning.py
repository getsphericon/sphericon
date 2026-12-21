from enum import Enum

class ConnectionStandingWarning(str, Enum):
    ProviderQuotaUnavailable = "providerQuotaUnavailable",
    ProviderStopped = "providerStopped",
    ProviderProbation = "providerProbation",
    ProviderSandbox = "providerSandbox",

