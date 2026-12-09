from enum import Enum

class NumberOperator(str, Enum):
    Gt = "gt",
    Gte = "gte",
    Lt = "lt",
    Lte = "lte",

