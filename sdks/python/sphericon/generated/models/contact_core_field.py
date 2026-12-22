from enum import Enum

class ContactCoreField(str, Enum):
    FirstName = "firstName",
    LastName = "lastName",
    TimeZone = "timeZone",
    Country = "country",
    Locale = "locale",
    Birthday = "birthday",
    City = "city",
    Avatar = "avatar",

