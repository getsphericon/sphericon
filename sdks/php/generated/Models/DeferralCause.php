<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class DeferralCause extends Enum {
    public const PROVIDER_LIMIT = "provider_limit";
    public const SEND_CAP = "send_cap";
    public const PROVIDER = "provider";
    public const SENDING_WINDOW = "sending_window";
    public const FREQUENCY_CAP = "frequency_cap";
}
