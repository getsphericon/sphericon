<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class RuleActionType extends Enum {
    public const APPLY_TAG = "apply_tag";
    public const REMOVE_TAG = "remove_tag";
    public const ENROLL = "enroll";
    public const HTTP = "http";
    public const NOTIFY = "notify";
    public const SET_FIELD = "set_field";
    public const RECORD_OPT_OUT = "record_opt_out";
}
