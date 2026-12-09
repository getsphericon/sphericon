from enum import Enum

class SkippedReason(str, Enum):
    Suppressed = "suppressed",
    Unsubscribed_everything = "unsubscribed_everything",
    Unsubscribed_source = "unsubscribed_source",
    Control_group = "control_group",
    Unconfirmed = "unconfirmed",
    No_destination = "no_destination",
    Contact_erased = "contact_erased",
    No_local_time = "no_local_time",
    Frequency_cap = "frequency_cap",

