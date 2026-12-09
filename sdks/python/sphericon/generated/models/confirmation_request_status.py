from enum import Enum

class ConfirmationRequestStatus(str, Enum):
    Accepted = "accepted",
    Confirmed = "confirmed",

