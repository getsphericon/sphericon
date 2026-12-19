from enum import Enum

class IntegrationProvider(str, Enum):
    Smtp = "smtp",
    Ses = "ses",
    Inbox = "inbox",
    Telegram = "telegram",
    Sms = "sms",
    Generic = "generic",

