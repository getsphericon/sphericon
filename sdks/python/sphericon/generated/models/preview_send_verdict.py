from enum import Enum

class PreviewSendVerdict(str, Enum):
    Sent = "sent",
    Deferred = "deferred",
    Skipped = "skipped",

