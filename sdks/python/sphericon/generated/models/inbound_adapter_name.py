from enum import Enum

class InboundAdapterName(str, Enum):
    Ses = "ses",
    Postmark = "postmark",
    Mailgun = "mailgun",
    Twilio = "twilio",
    Telegram = "telegram",

