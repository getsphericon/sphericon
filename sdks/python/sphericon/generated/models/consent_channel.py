from enum import Enum

class ConsentChannel(str, Enum):
    Email = "email",
    Telegram = "telegram",
    Sms = "sms",

