from enum import Enum

class MessageSurface(str, Enum):
    Broadcast = "broadcast",
    Automation = "automation",
    Transactional = "transactional",
    Confirmation = "confirmation",
    Test = "test",
    Preference = "preference",

