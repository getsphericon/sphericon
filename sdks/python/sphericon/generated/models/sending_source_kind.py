from enum import Enum

class SendingSourceKind(str, Enum):
    Everything = "everything",
    Broadcasts = "broadcasts",
    Automation = "automation",
    Topic = "topic",

