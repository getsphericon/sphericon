from enum import Enum

class CallbackSetup(str, Enum):
    Registered = "registered",
    Manual = "manual",
    None_ = "none",

