from enum import Enum

class AutomationStepKind(str, Enum):
    Email = "email",
    Telegram = "telegram",
    Sms = "sms",
    Wait = "wait",
    Wait_until = "wait_until",
    Apply_tag = "apply_tag",
    Remove_tag = "remove_tag",
    Http = "http",
    End = "end",
    Branch = "branch",
    Split = "split",
    Wait_for_event = "wait_for_event",
    Enroll = "enroll",
    Set_field = "set_field",
    Notify = "notify",
    Record_opt_out = "record_opt_out",

