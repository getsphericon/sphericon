from enum import Enum

class StreamImportState(str, Enum):
    Idle = "idle",
    Running = "running",
    Paused = "paused",
    Complete = "complete",
    Failed = "failed",

