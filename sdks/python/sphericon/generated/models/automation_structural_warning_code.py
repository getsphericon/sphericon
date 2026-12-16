from enum import Enum

class AutomationStructuralWarningCode(str, Enum):
    Purchase_ending_missing = "purchase_ending_missing",
    Send_before_wait = "send_before_wait",
    Repeat_order_skipped = "repeat_order_skipped",

