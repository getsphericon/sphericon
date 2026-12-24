<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class MessageDeliveryState extends Enum {
    public const PENDING = "pending";
    public const SENT = "sent";
    public const SKIPPED = "skipped";
    public const FAILED = "failed";
    public const UNCONFIRMED = "unconfirmed";
    public const DELIVERED = "delivered";
    public const BOUNCED = "bounced";
    public const UNDELIVERED = "undelivered";
}
