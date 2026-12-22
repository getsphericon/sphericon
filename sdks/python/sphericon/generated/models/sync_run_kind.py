from enum import Enum

class SyncRunKind(str, Enum):
    Import_ = "import",
    Reconciliation = "reconciliation",

