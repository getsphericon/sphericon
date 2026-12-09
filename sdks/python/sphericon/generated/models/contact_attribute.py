from enum import Enum

class ContactAttribute(str, Enum):
    Email = "email",
    Phone = "phone",
    Subject_id = "subject_id",
    First_name = "first_name",
    Last_name = "last_name",
    Time_zone = "time_zone",
    Country = "country",
    Locale = "locale",
    City = "city",

