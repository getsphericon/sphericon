from enum import Enum

class SyncRunSkipReason(str, Enum):
    Email_invalid = "email_invalid",
    Phone_invalid = "phone_invalid",
    Data_invalid = "data_invalid",
    Record_unreadable = "record_unreadable",
    Record_unsupported = "record_unsupported",

