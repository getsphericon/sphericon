from enum import Enum

class RuleActionType(str, Enum):
    Apply_tag = "apply_tag",
    Remove_tag = "remove_tag",
    Enroll = "enroll",
    Http = "http",
    Notify = "notify",
    Set_field = "set_field",
    Record_opt_out = "record_opt_out",

