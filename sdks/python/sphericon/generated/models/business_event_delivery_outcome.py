from enum import Enum

class BusinessEventDeliveryOutcome(str, Enum):
    Ignored = "ignored",
    Pending = "pending",
    Applied = "applied",
    Conflict = "conflict",
    Invalid = "invalid",
    Failed = "failed",
    Discarded = "discarded",

