from enum import Enum

class SuppressionReason(str, Enum):
    Bounce = "bounce",
    Soft_bounce_run = "soft_bounce_run",
    Complaint = "complaint",
    Manual = "manual",

