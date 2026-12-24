from enum import Enum

class EventPropertyType(str, Enum):
    Text = "text",
    Number = "number",
    Boolean = "boolean",
    List_ = "list",
    Object = "object",
    Null = "null",

