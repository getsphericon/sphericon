from enum import Enum

class SyncRunErrorCode(str, Enum):
    Authorization_rejected = "authorization_rejected",
    Permission_denied = "permission_denied",
    Setup_required = "setup_required",
    Settings_rejected = "settings_rejected",
    Records_rejected = "records_rejected",
    Stream_unsupported = "stream_unsupported",
    Service_unavailable = "service_unavailable",

