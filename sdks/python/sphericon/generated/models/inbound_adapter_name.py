from enum import Enum

class InboundAdapterName(str, Enum):
    Ses = "ses",
    Postmark = "postmark",
    Mailgun = "mailgun",
    Twilio = "twilio",
    Generic = "generic",
    Telegram = "telegram",

