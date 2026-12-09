from enum import Enum

class ConditionCombinator(str, Enum):
    And_ = "and",
    Or_ = "or",

