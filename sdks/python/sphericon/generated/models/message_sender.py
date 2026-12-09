from enum import Enum

class MessageSender(str, Enum):
    Broadcast = "broadcast",
    Automation = "automation",

