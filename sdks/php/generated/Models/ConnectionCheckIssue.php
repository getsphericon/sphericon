<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ConnectionCheckIssue extends Enum {
    public const UNSUPPORTED = "unsupported";
    public const INVALID_CREDENTIALS = "invalidCredentials";
    public const PERMISSION_DENIED = "permissionDenied";
    public const SETUP_REQUIRED = "setupRequired";
    public const TEMPORARILY_UNAVAILABLE = "temporarilyUnavailable";
}
