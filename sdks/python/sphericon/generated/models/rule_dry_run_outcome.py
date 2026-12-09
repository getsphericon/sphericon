from enum import Enum

class RuleDryRunOutcome(str, Enum):
    Would_fire = "would_fire",
    Not_triggered = "not_triggered",
    No_contact = "no_contact",
    Machine = "machine",
    Backfill = "backfill",
    Condition_not_met = "condition_not_met",

