from enum import Enum

class IntegrationProvider(str, Enum):
    Smtp = "smtp",
    Ses = "ses",
    Telegram = "telegram",
    Sms = "sms",
    Generic = "generic",

