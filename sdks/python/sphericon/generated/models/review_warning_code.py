from enum import Enum

class ReviewWarningCode(str, Enum):
    Content = "content",
    Send_cap = "send_cap",
    Volume_jump = "volume_jump",

