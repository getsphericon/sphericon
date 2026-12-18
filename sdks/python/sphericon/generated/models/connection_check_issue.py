from enum import Enum

class ConnectionCheckIssue(str, Enum):
    Unsupported = "unsupported",
    InvalidCredentials = "invalidCredentials",
    PermissionDenied = "permissionDenied",
    SetupRequired = "setupRequired",
    TemporarilyUnavailable = "temporarilyUnavailable",

