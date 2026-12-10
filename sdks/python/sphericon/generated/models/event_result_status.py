from enum import Enum

class EventResultStatus(str, Enum):
    Accepted = "accepted",
    Failed = "failed",

