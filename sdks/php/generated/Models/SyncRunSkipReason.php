<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class SyncRunSkipReason extends Enum {
    public const EMAIL_INVALID = "email_invalid";
    public const PHONE_INVALID = "phone_invalid";
    public const DATA_INVALID = "data_invalid";
    public const RECORD_UNREADABLE = "record_unreadable";
    public const RECORD_UNSUPPORTED = "record_unsupported";
}
