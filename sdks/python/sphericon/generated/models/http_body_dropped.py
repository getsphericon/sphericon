from enum import Enum

class HttpBodyDropped(str, Enum):
    Not_json = "not_json",
    Not_object = "not_object",
    Too_large = "too_large",

