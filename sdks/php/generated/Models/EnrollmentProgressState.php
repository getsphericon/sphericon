<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class EnrollmentProgressState extends Enum {
    public const ACTIVE = "active";
    public const COMPLETED = "completed";
    public const FAILED = "failed";
    public const EXITED = "exited";
    public const GOAL_REACHED = "goal_reached";
}
