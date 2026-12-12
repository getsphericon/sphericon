from enum import Enum

class ContactExportVisitorNamespace(str, Enum):
    Tracker = "tracker",
    Segment = "segment",
    Rudderstack = "rudderstack",

