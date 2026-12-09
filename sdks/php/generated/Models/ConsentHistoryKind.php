<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ConsentHistoryKind extends Enum {
    public const CONFIRMED = "confirmed";
    public const OPTED_OUT = "opted_out";
    public const RETURNED = "returned";
    public const SUPPRESSED = "suppressed";
    public const SUPPRESSION_LIFTED = "suppression_lifted";
    public const TRACKING_GRANTED = "tracking_granted";
    public const TRACKING_DENIED = "tracking_denied";
}
