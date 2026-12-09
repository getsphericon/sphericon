from enum import Enum

class MxFailureBehavior(str, Enum):
    Fall_back = "fall_back",
    Reject = "reject",

