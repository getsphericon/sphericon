<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class ProviderCapability extends Enum {
    public const SMS_SEND = "smsSend";
    public const DELIVERY_CALLBACKS = "deliveryCallbacks";
    public const HOOK_SETUP = "hookSetup";
    public const TELEGRAM_BOT = "telegramBot";
    public const EMAIL_SEND = "emailSend";
}
