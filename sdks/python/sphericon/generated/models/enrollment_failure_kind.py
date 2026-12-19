from enum import Enum

class EnrollmentFailureKind(str, Enum):
    Timeout = "timeout",
    Blocked_address = "blocked_address",
    Http_status = "http_status",
    Network = "network",
    Execution = "execution",
    Invalid_body = "invalid_body",

