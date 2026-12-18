<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class StepMessageState extends Enum {
    public const PENDING = "pending";
    public const SENT = "sent";
    public const SKIPPED = "skipped";
    public const FAILED = "failed";
    public const UNCONFIRMED = "unconfirmed";
}
