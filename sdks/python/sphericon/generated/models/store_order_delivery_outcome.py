from enum import Enum

class StoreOrderDeliveryOutcome(str, Enum):
    Ignored = "ignored",
    Pending = "pending",
    Applied = "applied",
    Conflict = "conflict",
    Invalid = "invalid",
    Failed = "failed",
    Discarded = "discarded",

