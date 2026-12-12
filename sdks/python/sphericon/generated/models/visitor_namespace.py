from enum import Enum

class VisitorNamespace(str, Enum):
    Tracker = "tracker",
    Segment = "segment",
    Rudderstack = "rudderstack",

