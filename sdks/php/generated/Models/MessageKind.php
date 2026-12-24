<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class MessageKind extends Enum {
    public const BROADCAST = "broadcast";
    public const AUTOMATION = "automation";
    public const TRANSACTIONAL = "transactional";
    public const CONFIRMATION = "confirmation";
    public const PREFERENCE = "preference";
}
