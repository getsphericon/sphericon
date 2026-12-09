from enum import Enum

class AuditCredentialKind(str, Enum):
    Session = "session",
    Personal_token = "personal_token",
    Agent_connection = "agent_connection",
    Api_token = "api_token",

