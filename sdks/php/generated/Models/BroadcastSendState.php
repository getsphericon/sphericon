<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class BroadcastSendState extends Enum {
    public const DRAFT = "draft";
    public const SCHEDULED = "scheduled";
    public const SENDING = "sending";
    public const SENT = "sent";
    public const FAILED = "failed";
    public const CANCELLED = "cancelled";
}
