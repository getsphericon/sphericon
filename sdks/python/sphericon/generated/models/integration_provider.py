from enum import Enum

class IntegrationProvider(str, Enum):
    Smtp = "smtp",
    Ses = "ses",
    Sms = "sms",
    Generic = "generic",

