from enum import Enum

class UsedByKind(str, Enum):
    Broadcast = "broadcast",
    Automation = "automation",
    Segment = "segment",
    SegmentErasure = "segmentErasure",
    Rule = "rule",
    Enrollment = "enrollment",
    OnsiteForm = "onsiteForm",

