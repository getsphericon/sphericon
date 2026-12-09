from enum import Enum

class EventBatchStatus(str, Enum):
    Accepted = "accepted",
    Failed = "failed",

