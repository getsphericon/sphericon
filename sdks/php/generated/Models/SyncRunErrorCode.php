<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class SyncRunErrorCode extends Enum {
    public const AUTHORIZATION_REJECTED = "authorization_rejected";
    public const PERMISSION_DENIED = "permission_denied";
    public const SETUP_REQUIRED = "setup_required";
    public const SETTINGS_REJECTED = "settings_rejected";
    public const RECORDS_REJECTED = "records_rejected";
    public const STREAM_UNSUPPORTED = "stream_unsupported";
    public const SERVICE_UNAVAILABLE = "service_unavailable";
}
