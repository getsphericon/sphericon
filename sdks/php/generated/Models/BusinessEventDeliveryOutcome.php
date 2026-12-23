<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class BusinessEventDeliveryOutcome extends Enum {
    public const IGNORED = "ignored";
    public const PENDING = "pending";
    public const APPLIED = "applied";
    public const CONFLICT = "conflict";
    public const INVALID = "invalid";
    public const FAILED = "failed";
    public const DISCARDED = "discarded";
}
