from enum import Enum

class SyncRunAction(str, Enum):
    Retry = "retry",
    Authorize = "authorize",
    Wait = "wait",

