from enum import Enum

class ContactExportSource(str, Enum):
    Manual = "manual",
    Api = "api",
    Tracker = "tracker",
    Import_ = "import",
    Instance = "instance",

