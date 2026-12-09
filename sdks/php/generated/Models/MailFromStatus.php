<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class MailFromStatus extends Enum {
    public const PENDING = "pending";
    public const SUCCESS = "success";
    public const FAILED = "failed";
    public const TEMPORARY_FAILURE = "temporary_failure";
}
