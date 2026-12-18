from enum import Enum

class StepMessageState(str, Enum):
    Pending = "pending",
    Sent = "sent",
    Skipped = "skipped",
    Failed = "failed",
    Unconfirmed = "unconfirmed",

