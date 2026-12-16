from enum import Enum

class AutomationWarningSetting(str, Enum):
    ExitEvents = "exitEvents",
    EntryPolicy = "entryPolicy",

