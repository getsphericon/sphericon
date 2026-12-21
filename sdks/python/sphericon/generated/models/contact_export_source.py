from enum import Enum

class ContactExportSource(str, Enum):
    Manual = "manual",
    Api = "api",
    Tracker = "tracker",
    Import_ = "import",
    Instance = "instance",
    Event_source = "event_source",
    Onsite_form = "onsite_form",
    Data_source = "data_source",

