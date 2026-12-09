from enum import Enum

class SuppressionChannel(str, Enum):
    Email = "email",
    Telegram = "telegram",
    Sms = "sms",

