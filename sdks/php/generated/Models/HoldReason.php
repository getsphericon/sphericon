<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class HoldReason extends Enum {
    public const WORKSPACE_SUSPENDED = "workspace_suspended";
    public const WORKSPACE_PENDING_DELETION = "workspace_pending_deletion";
    public const STAFF_HOLD = "staff_hold";
    public const NO_INTEGRATION = "no_integration";
    public const NO_CONNECTION = "no_connection";
    public const UNVERIFIED_DOMAIN = "unverified_domain";
    public const PROVIDER_STOPPED = "provider_stopped";
    public const PROVIDER_REFUSED = "provider_refused";
    public const SETTINGS_UNUSABLE = "settings_unusable";
    public const HIGH_BOUNCES = "high_bounces";
    public const CONTENT_REFUSED = "content_refused";
}
