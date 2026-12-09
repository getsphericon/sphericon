from enum import Enum

class EngagementTrackingProvenance(str, Enum):
    Page = "page",
    Manual = "manual",
    Imported = "imported",
    Onsite_form = "onsite_form",

