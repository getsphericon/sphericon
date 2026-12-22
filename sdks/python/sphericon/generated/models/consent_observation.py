from enum import Enum

class ConsentObservation(str, Enum):
    Stop = "stop",
    Start = "start",
    Tracking_denied = "tracking_denied",
    Tracking_granted = "tracking_granted",

