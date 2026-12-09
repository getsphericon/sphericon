from enum import Enum

class AuthorKind(str, Enum):
    User = "user",
    Api_token = "api_token",
    Agent_connection = "agent_connection",

