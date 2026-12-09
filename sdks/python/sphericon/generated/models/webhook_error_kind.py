from enum import Enum

class WebhookErrorKind(str, Enum):
    Timeout = "timeout",
    Blocked_address = "blocked_address",
    Http_status = "http_status",
    Network = "network",

