<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class WebhookErrorKind extends Enum {
    public const TIMEOUT = "timeout";
    public const BLOCKED_ADDRESS = "blocked_address";
    public const HTTP_STATUS = "http_status";
    public const NETWORK = "network";
}
