from enum import Enum

class AutomationReportPeriod(str, Enum):
    Sevend = "7d",
    OneFourd = "14d",
    ThreeZerod = "30d",
    NineZerod = "90d",

