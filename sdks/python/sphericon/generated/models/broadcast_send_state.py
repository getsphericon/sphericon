from enum import Enum

class BroadcastSendState(str, Enum):
    Draft = "draft",
    Scheduled = "scheduled",
    Sending = "sending",
    Sent = "sent",
    Failed = "failed",
    Cancelled = "cancelled",

