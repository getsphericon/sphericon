from enum import Enum

class GenericReport(str, Enum):
    Complaint = "complaint",
    Delivery = "delivery",

