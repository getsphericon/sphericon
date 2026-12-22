from enum import Enum

class WebhookAttemptOrigin(str, Enum):
    Schedule = "schedule",
    Redelivery = "redelivery",
    Test = "test",

