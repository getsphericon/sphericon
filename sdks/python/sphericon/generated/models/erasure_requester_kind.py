from enum import Enum

class ErasureRequesterKind(str, Enum):
    User = "user",
    Api_token = "api_token",

