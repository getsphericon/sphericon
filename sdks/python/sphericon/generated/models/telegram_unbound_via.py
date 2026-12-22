from enum import Enum

class TelegramUnboundVia(str, Enum):
    Moved = "moved",
    Gone = "gone",

