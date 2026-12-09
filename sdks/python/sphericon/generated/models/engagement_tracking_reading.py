from enum import Enum

class EngagementTrackingReading(str, Enum):
    Granted = "granted",
    Denied = "denied",
    Default = "default",

