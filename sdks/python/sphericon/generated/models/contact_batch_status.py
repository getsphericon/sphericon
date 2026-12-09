from enum import Enum

class ContactBatchStatus(str, Enum):
    Created = "created",
    Updated = "updated",
    Failed = "failed",

