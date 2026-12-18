from enum import Enum

class ConnectionCheckState(str, Enum):
    Available = "available",
    Unavailable = "unavailable",
    Unknown = "unknown",

