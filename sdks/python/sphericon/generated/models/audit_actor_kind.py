from enum import Enum

class AuditActorKind(str, Enum):
    User = "user",
    Api_token = "api_token",
    Staff = "staff",
    System = "system",

