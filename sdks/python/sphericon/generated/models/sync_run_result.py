from enum import Enum

class SyncRunResult(str, Enum):
    Running = "running",
    Paused = "paused",
    Succeeded = "succeeded",
    Failed = "failed",
    Stopped = "stopped",

