from enum import Enum

class FrequencyCapChannel(str, Enum):
    Email = "email",
    Sms = "sms",
    Telegram = "telegram",

