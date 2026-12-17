<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class InboundAdapterName extends Enum {
    public const SES = "ses";
    public const POSTMARK = "postmark";
    public const MAILGUN = "mailgun";
    public const TWILIO = "twilio";
    public const TELEGRAM = "telegram";
}
