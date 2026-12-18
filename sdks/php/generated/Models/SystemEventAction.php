<?php

namespace Sphericon\Generated\Models;

use Microsoft\Kiota\Abstractions\Enum;

class SystemEventAction extends Enum {
    public const ONSITE_FORM_SHOWN = "onsite_form.shown";
    public const ONSITE_FORM_CLOSED = "onsite_form.closed";
    public const ONSITE_FORM_CLICKED = "onsite_form.clicked";
    public const ONSITE_FORM_SUBMITTED = "onsite_form.submitted";
    public const CONTACT_CREATED = "contact.created";
    public const MESSAGE_CLICKED = "message.clicked";
    public const MESSAGE_SENT = "message.sent";
    public const MESSAGE_SKIPPED = "message.skipped";
    public const MESSAGE_FAILED = "message.failed";
    public const MESSAGE_UNCONFIRMED = "message.unconfirmed";
    public const EMAIL_DELIVERED = "email.delivered";
    public const EMAIL_DELAYED = "email.delayed";
    public const EMAIL_DROPPED = "email.dropped";
    public const EMAIL_OPENED = "email.opened";
    public const EMAIL_UNSUBSCRIBED = "email.unsubscribed";
    public const EMAIL_BOUNCED = "email.bounced";
    public const EMAIL_COMPLAINED = "email.complained";
    public const EMAIL_CONFIRMED = "email.confirmed";
    public const CONTACT_TAGGED = "contact.tagged";
    public const CONTACT_UNTAGGED = "contact.untagged";
    public const CONTACT_FIELD_CHANGED = "contact.field_changed";
    public const AUTOMATION_ENROLLED = "automation.enrolled";
    public const AUTOMATION_COMPLETED = "automation.completed";
    public const AUTOMATION_GOAL_REACHED = "automation.goal_reached";
    public const AUTOMATION_EXITED = "automation.exited";
    public const AUTOMATION_FAILED = "automation.failed";
    public const TELEGRAM_BOUND = "telegram.bound";
    public const TELEGRAM_UNBOUND = "telegram.unbound";
    public const TELEGRAM_RECEIVED = "telegram.received";
    public const TELEGRAM_UNSUBSCRIBED = "telegram.unsubscribed";
    public const TELEGRAM_RESUBSCRIBED = "telegram.resubscribed";
    public const SMS_RECEIVED = "sms.received";
    public const SMS_DELIVERED = "sms.delivered";
    public const SMS_UNDELIVERED = "sms.undelivered";
    public const SMS_CONFIRMED = "sms.confirmed";
    public const SMS_UNSUBSCRIBED = "sms.unsubscribed";
    public const EMAIL_ENGAGEMENT_TRACKING_GRANTED = "email.engagement_tracking_granted";
    public const EMAIL_ENGAGEMENT_TRACKING_DENIED = "email.engagement_tracking_denied";
    public const SMS_ENGAGEMENT_TRACKING_GRANTED = "sms.engagement_tracking_granted";
    public const SMS_ENGAGEMENT_TRACKING_DENIED = "sms.engagement_tracking_denied";
    public const TELEGRAM_ENGAGEMENT_TRACKING_GRANTED = "telegram.engagement_tracking_granted";
    public const TELEGRAM_ENGAGEMENT_TRACKING_DENIED = "telegram.engagement_tracking_denied";
    public const EMAIL_RESUBSCRIBED = "email.resubscribed";
    public const CONTACT_ERASED = "contact.erased";
    public const CONTACT_CONSENT_SUPERSEDED = "contact.consent_superseded";
    public const CONTACT_OPT_OUTS_CARRIED = "contact.opt_outs_carried";
}
