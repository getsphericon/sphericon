from enum import Enum

class WebhookAttemptOutcome(str, Enum):
    Delivered = "delivered",
    Failed = "failed",

