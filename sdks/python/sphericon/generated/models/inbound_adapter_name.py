from enum import Enum

class InboundAdapterName(str, Enum):
    Ses = "ses",
    Postmark = "postmark",
    Mailgun = "mailgun",
    Telegram = "telegram",

