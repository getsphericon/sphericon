from enum import Enum

class UsedByKind(str, Enum):
    Broadcast = "broadcast",
    Automation = "automation",
    Segment = "segment",
    Rule = "rule",
    Enrollment = "enrollment",

