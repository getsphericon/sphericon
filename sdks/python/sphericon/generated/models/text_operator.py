from enum import Enum

class TextOperator(str, Enum):
    Eq = "eq",
    Neq = "neq",
    Contains = "contains",
    BeginsWith = "beginsWith",

