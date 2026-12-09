from enum import Enum

class AttentionSeverity(str, Enum):
    Blocked = "blocked",
    Degraded = "degraded",
    Notice = "notice",

