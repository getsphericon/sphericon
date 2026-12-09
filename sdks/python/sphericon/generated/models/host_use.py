from enum import Enum

class HostUse(str, Enum):
    Link = "link",
    Image = "image",
    Http = "http",

