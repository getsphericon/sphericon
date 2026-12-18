from enum import Enum

class StepOutcome(str, Enum):
    Done = "done",
    Skipped = "skipped",
    Path = "path",

