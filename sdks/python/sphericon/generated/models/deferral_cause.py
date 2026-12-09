from enum import Enum

class DeferralCause(str, Enum):
    Provider_limit = "provider_limit",
    Send_cap = "send_cap",
    Provider = "provider",
    Sending_window = "sending_window",
    Frequency_cap = "frequency_cap",

