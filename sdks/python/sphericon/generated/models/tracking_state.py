from enum import Enum

class TrackingState(str, Enum):
    Pending = "pending",
    Dns_verified = "dns_verified",
    Serving = "serving",

