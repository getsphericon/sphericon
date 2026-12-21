from enum import Enum

class BusinessOperationKind(str, Enum):
    Identify = "identify",
    Track = "track",
    Order = "order",
    Other = "other",

