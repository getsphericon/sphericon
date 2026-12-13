from enum import Enum

class EnrollmentProgressState(str, Enum):
    Active = "active",
    Completed = "completed",
    Failed = "failed",
    Exited = "exited",
    Goal_reached = "goal_reached",

