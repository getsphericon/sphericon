from enum import Enum

class EnrollmentExitReason(str, Enum):
    Configured = "configured",
    Deactivated = "deactivated",
    Direct = "direct",
    Telegram_link = "telegram_link",
    Reply = "reply",
    Merged = "merged",

