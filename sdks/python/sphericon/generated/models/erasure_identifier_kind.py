from enum import Enum

class ErasureIdentifierKind(str, Enum):
    Email = "email",
    Visitor_id = "visitor_id",
    Contact_id = "contact_id",
    User_id = "user_id",
    Phone = "phone",

