from enum import Enum

class EntryPolicy(str, Enum):
    Once = "once",
    Again = "again",

