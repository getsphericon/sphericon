from enum import Enum

class SyncRunState(str, Enum):
    Running = "running",
    Paused = "paused",
    Succeeded = "succeeded",
    Failed = "failed",
    Stopped = "stopped",

