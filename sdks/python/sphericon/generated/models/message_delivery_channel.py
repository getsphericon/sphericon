from enum import Enum

class MessageDeliveryChannel(str, Enum):
    Email = "email",
    Sms = "sms",

