<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class StreamImportState extends Enum {
    public const IDLE = "idle";
    public const RUNNING = "running";
    public const PAUSED = "paused";
    public const COMPLETE = "complete";
    public const FAILED = "failed";
}
