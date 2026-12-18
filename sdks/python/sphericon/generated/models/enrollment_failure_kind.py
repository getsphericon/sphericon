from enum import Enum

class EnrollmentFailureKind(str, Enum):
    Execution = "execution",
    Invalid_body = "invalid_body",
    Timeout = "timeout",
    Blocked_address = "blocked_address",
    Http_status = "http_status",
    Network = "network",

