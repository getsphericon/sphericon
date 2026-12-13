from enum import Enum

class TrackingDomainRotationState(str, Enum):
    Current = "current",
    Replacement = "replacement",
    Retired = "retired",

