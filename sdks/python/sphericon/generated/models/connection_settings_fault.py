from enum import Enum

class ConnectionSettingsFault(str, Enum):
    Unreadable = "unreadable",
    UnsupportedVersion = "unsupportedVersion",
    Invalid = "invalid",
    NotOffered = "notOffered",

