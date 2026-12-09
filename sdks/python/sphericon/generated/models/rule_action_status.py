from enum import Enum

class RuleActionStatus(str, Enum):
    Succeeded = "succeeded",
    Failed = "failed",
    Skipped = "skipped",
    Pending = "pending",

