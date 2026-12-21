from enum import Enum

class TopicSubscriptionState(str, Enum):
    Inactive = "inactive",
    Active = "active",
    Pending = "pending",
    Failed = "failed",

