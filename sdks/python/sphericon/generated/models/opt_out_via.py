from enum import Enum

class OptOutVia(str, Enum):
    Keyword = "keyword",
    Button = "button",
    Block = "block",
    Link = "link",
    One_click = "one_click",
    Refused_send = "refused_send",
    Manual = "manual",
    Api = "api",
    Imported = "imported",
    Address_change = "address_change",
    Action = "action",

