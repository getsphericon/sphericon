<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class SkippedEntryReason extends Enum {
    public const NO_ENROLLMENT_KEY = "no_enrollment_key";
    public const CYCLE = "cycle";
    public const ACTIVE_ENROLLMENT = "active_enrollment";
    public const ONCE = "once";
    public const COOLDOWN = "cooldown";
    public const ENROLLMENT_CEILING = "enrollment_ceiling";
    public const MISSED = "missed";
    public const SEND_LOCKED = "send_locked";
}
