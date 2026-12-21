from enum import Enum

class StoreOrderEventOutcome(str, Enum):
    Ignored = "ignored",
    Pending = "pending",
    Applied = "applied",
    Conflict = "conflict",
    Invalid = "invalid",
    Failed = "failed",
    Discarded = "discarded",

