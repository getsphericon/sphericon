from enum import Enum

class CustomerImportMode(str, Enum):
    Disabled = "disabled",
    All = "all",
    Manual = "manual",

