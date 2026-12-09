from enum import Enum

class CapturedMessageSurface(str, Enum):
    Broadcast = "broadcast",
    Automation = "automation",
    Transactional = "transactional",
    Confirmation = "confirmation",
    Test = "test",

