from enum import Enum

class WaitUntilWentOn(str, Enum):
    Past = "past",
    No_date = "no_date",
    Beyond_bound = "beyond_bound",

