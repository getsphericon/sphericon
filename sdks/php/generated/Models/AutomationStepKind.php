<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class AutomationStepKind extends Enum {
    public const APPLY_TAG = "apply_tag";
    public const REMOVE_TAG = "remove_tag";
    public const ENROLL = "enroll";
    public const HTTP = "http";
    public const NOTIFY = "notify";
    public const SET_FIELD = "set_field";
    public const RECORD_OPT_OUT = "record_opt_out";
    public const EMAIL = "email";
    public const TELEGRAM = "telegram";
    public const SMS = "sms";
    public const WAIT = "wait";
    public const WAIT_UNTIL = "wait_until";
    public const END = "end";
    public const BRANCH = "branch";
    public const SPLIT = "split";
    public const WAIT_FOR_EVENT = "wait_for_event";
}
