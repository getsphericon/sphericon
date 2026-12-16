from enum import Enum

class ConfirmationProvenance(str, Enum):
    Double_opt_in = "double_opt_in",
    Keyword = "keyword",
    Imported = "imported",
    Grandfathered = "grandfathered",
    Carried = "carried",

