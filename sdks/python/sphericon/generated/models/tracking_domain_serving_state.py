from enum import Enum

class TrackingDomainServingState(str, Enum):
    Pending = "pending",
    Dns_verified = "dns_verified",
    Serving = "serving",

