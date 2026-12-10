from enum import Enum

class MessageStatus(str, Enum):
    Pending = "pending",
    Sent = "sent",
    Delivered = "delivered",
    Bounced = "bounced",
    Skipped = "skipped",
    Failed = "failed",

