<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class RuleDryRunOutcome extends Enum {
    public const WOULD_FIRE = "would_fire";
    public const NOT_TRIGGERED = "not_triggered";
    public const NO_CONTACT = "no_contact";
    public const MACHINE = "machine";
    public const BACKFILL = "backfill";
    public const CONDITION_NOT_MET = "condition_not_met";
}
