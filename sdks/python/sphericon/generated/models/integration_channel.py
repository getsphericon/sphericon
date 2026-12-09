from enum import Enum

class IntegrationChannel(str, Enum):
    Email = "email",
    Sms = "sms",
    Telegram = "telegram",

