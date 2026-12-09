<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class AuditActorKind extends Enum {
    public const USER = "user";
    public const API_TOKEN = "api_token";
    public const STAFF = "staff";
    public const SYSTEM = "system";
}
