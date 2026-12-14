from enum import Enum

class MessageDeliveryState(str, Enum):
    Pending = "pending",
    Sent = "sent",
    Delivered = "delivered",
    Bounced = "bounced",
    Skipped = "skipped",
    Failed = "failed",
    Unconfirmed = "unconfirmed",

