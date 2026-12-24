from enum import Enum

class MessageDeliveryState(str, Enum):
    Pending = "pending",
    Sent = "sent",
    Skipped = "skipped",
    Failed = "failed",
    Unconfirmed = "unconfirmed",
    Delivered = "delivered",
    Bounced = "bounced",
    Undelivered = "undelivered",

