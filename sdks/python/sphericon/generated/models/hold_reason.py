from enum import Enum

class HoldReason(str, Enum):
    Workspace_suspended = "workspace_suspended",
    Workspace_pending_deletion = "workspace_pending_deletion",
    Staff_hold = "staff_hold",
    No_integration = "no_integration",
    No_connection = "no_connection",
    Unverified_domain = "unverified_domain",
    Provider_stopped = "provider_stopped",
    Provider_refused = "provider_refused",
    Settings_unusable = "settings_unusable",
    High_bounces = "high_bounces",
    Content_refused = "content_refused",

