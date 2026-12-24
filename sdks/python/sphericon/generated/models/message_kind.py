from enum import Enum

class MessageKind(str, Enum):
    Broadcast = "broadcast",
    Automation = "automation",
    Transactional = "transactional",
    Confirmation = "confirmation",
    Preference = "preference",

