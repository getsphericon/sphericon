from enum import Enum

class EngagementTrackingDecision(str, Enum):
    Track = "track",
    Dont_track = "dont_track",

