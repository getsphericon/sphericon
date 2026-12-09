from enum import Enum

class SmsFromKind(str, Enum):
    Number = "number",
    Alphanumeric = "alphanumeric",
    MessagingService = "messagingService",

