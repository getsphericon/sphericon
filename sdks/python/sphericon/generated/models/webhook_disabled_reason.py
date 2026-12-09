from enum import Enum

class WebhookDisabledReason(str, Enum):
    Owner = "owner",
    Gone = "gone",
    Persistent_failure = "persistent_failure",

