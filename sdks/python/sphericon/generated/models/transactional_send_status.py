from enum import Enum

class TransactionalSendStatus(str, Enum):
    Sent = "sent",
    Suppressed = "suppressed",

