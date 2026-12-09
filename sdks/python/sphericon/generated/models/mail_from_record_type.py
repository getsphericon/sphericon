from enum import Enum

class MailFromRecord_type(str, Enum):
    MX = "MX",
    TXT = "TXT",

