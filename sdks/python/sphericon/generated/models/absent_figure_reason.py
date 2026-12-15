from enum import Enum

class AbsentFigureReason(str, Enum):
    No_goal = "no_goal",
    Paths_unlike = "paths_unlike",

