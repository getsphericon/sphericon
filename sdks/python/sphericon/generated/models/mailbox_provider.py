from enum import Enum

class MailboxProvider(str, Enum):
    Gmail = "gmail",
    Microsoft_consumer = "microsoft_consumer",
    Microsoft_365 = "microsoft_365",
    Yahoo = "yahoo",
    Icloud = "icloud",
    Other = "other",

