<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ChannelState extends Enum {
    public const NONE = "none";
    public const MAY_RECEIVE = "may_receive";
    public const NEEDS_CONFIRMATION = "needs_confirmation";
    public const OPTED_OUT = "opted_out";
    public const SUPPRESSED = "suppressed";
}
