from enum import Enum

class RuleActionType(str, Enum):
    Apply_tag = "apply_tag",
    Remove_tag = "remove_tag",
    Enroll_automation = "enroll_automation",
    Http = "http",

