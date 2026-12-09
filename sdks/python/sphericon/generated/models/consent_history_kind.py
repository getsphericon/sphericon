from enum import Enum

class ConsentHistoryKind(str, Enum):
    Confirmed = "confirmed",
    Opted_out = "opted_out",
    Returned = "returned",
    Suppressed = "suppressed",
    Suppression_lifted = "suppression_lifted",
    Tracking_granted = "tracking_granted",
    Tracking_denied = "tracking_denied",

