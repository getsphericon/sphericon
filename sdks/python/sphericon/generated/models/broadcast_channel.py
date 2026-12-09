from enum import Enum

class BroadcastChannel(str, Enum):
    Email = "email",
    Telegram = "telegram",
    Sms = "sms",

