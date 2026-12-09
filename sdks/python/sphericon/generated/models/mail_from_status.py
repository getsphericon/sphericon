from enum import Enum

class MailFromStatus(str, Enum):
    Pending = "pending",
    Success = "success",
    Failed = "failed",
    Temporary_failure = "temporary_failure",

