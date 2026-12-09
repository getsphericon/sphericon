from enum import Enum

class CustomFieldType(str, Enum):
    String = "string",
    Number = "number",
    Bool = "bool",
    Datetime = "datetime",

