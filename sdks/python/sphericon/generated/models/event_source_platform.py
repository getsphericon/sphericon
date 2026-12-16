from enum import Enum

class EventSourcePlatform(str, Enum):
    Segment = "segment",
    Rudderstack = "rudderstack",

