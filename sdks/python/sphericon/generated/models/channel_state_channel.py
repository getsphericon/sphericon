from enum import Enum

class ChannelStateChannel(str, Enum):
    Email = "email",
    Sms = "sms",
    Telegram = "telegram",

