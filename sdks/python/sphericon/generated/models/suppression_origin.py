from enum import Enum

class SuppressionOrigin(str, Enum):
    Manual = "manual",
    Provider = "provider",
    Imported = "imported",

