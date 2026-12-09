<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class SkippedReason extends Enum {
    public const SUPPRESSED = "suppressed";
    public const UNSUBSCRIBED_EVERYTHING = "unsubscribed_everything";
    public const UNSUBSCRIBED_SOURCE = "unsubscribed_source";
    public const CONTROL_GROUP = "control_group";
    public const UNCONFIRMED = "unconfirmed";
    public const NO_DESTINATION = "no_destination";
    public const CONTACT_ERASED = "contact_erased";
    public const NO_LOCAL_TIME = "no_local_time";
    public const FREQUENCY_CAP = "frequency_cap";
}
