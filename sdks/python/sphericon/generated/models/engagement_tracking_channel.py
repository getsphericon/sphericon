from enum import Enum

class EngagementTrackingChannel(str, Enum):
    Email = "email",
    Sms = "sms",
    Telegram = "telegram",

