from enum import Enum

class BusinessOperationOutcome(str, Enum):
    Pending = "pending",
    Accepted = "accepted",
    Ignored = "ignored",
    Refused = "refused",
    Conflict = "conflict",
    Failed = "failed",
    Discarded = "discarded",

