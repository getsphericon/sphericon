from enum import Enum

class TrackingDomainRole(str, Enum):
    Current = "current",
    Replacement = "replacement",
    Retired = "retired",

