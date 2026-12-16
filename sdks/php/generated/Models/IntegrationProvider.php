<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class IntegrationProvider extends Enum {
    public const SMTP = "smtp";
    public const SES = "ses";
    public const INBOX = "inbox";
    public const TELEGRAM = "telegram";
    public const TWILIO = "twilio";
    public const SMS_HTTP = "smsHttp";
}
