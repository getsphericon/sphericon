from enum import Enum

class ConfirmationRequestOutcome(str, Enum):
    Sent = "sent",
    AlreadyConfirmed = "alreadyConfirmed",

