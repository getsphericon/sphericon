<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class BusinessOperationOutcome extends Enum {
    public const PENDING = "pending";
    public const ACCEPTED = "accepted";
    public const IGNORED = "ignored";
    public const REFUSED = "refused";
    public const CONFLICT = "conflict";
    public const FAILED = "failed";
    public const DISCARDED = "discarded";
}
