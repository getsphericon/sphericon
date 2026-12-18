from enum import Enum

class ConnectionHookState(str, Enum):
    SetupRequired = "setupRequired",
    Configured = "configured",
    Verified = "verified",

