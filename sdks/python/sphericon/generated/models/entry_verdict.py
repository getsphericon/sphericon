from enum import Enum

class EntryVerdict(str, Enum):
    Enrolled = "enrolled",
    Skipped = "skipped",

