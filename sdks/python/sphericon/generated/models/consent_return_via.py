from enum import Enum

class ConsentReturnVia(str, Enum):
    Confirmation = "confirmation",
    Page = "page",
    Api = "api",
    Start = "start",
    Unblock = "unblock",

