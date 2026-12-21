<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ContactExportSource extends Enum {
    public const MANUAL = "manual";
    public const API = "api";
    public const TRACKER = "tracker";
    public const IMPORT = "import";
    public const INSTANCE = "instance";
    public const EVENT_SOURCE = "event_source";
    public const ONSITE_FORM = "onsite_form";
    public const DATA_SOURCE = "data_source";
}
