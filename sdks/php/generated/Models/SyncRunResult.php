<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class SyncRunResult extends Enum {
    public const RUNNING = "running";
    public const PAUSED = "paused";
    public const SUCCEEDED = "succeeded";
    public const FAILED = "failed";
    public const STOPPED = "stopped";
}
