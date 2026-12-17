from enum import Enum

class OrderSubscriptionState(str, Enum):
    Inactive = "inactive",
    Registering = "registering",
    Active = "active",
    Releasing = "releasing",

