<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class MessageSurface extends Enum {
    public const BROADCAST = "broadcast";
    public const AUTOMATION = "automation";
    public const TRANSACTIONAL = "transactional";
    public const CONFIRMATION = "confirmation";
    public const TEST = "test";
    public const PREFERENCE = "preference";
}
