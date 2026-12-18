package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The action of an Event that Sphericon records.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SystemEventAction implements ValuedEnum {
    Onsite_formShown("onsite_form.shown"),
    Onsite_formClosed("onsite_form.closed"),
    Onsite_formClicked("onsite_form.clicked"),
    Onsite_formSubmitted("onsite_form.submitted"),
    ContactCreated("contact.created"),
    MessageClicked("message.clicked"),
    MessageSent("message.sent"),
    MessageSkipped("message.skipped"),
    MessageFailed("message.failed"),
    MessageUnconfirmed("message.unconfirmed"),
    EmailDelivered("email.delivered"),
    EmailDelayed("email.delayed"),
    EmailDropped("email.dropped"),
    EmailOpened("email.opened"),
    EmailUnsubscribed("email.unsubscribed"),
    EmailBounced("email.bounced"),
    EmailComplained("email.complained"),
    EmailConfirmed("email.confirmed"),
    ContactTagged("contact.tagged"),
    ContactUntagged("contact.untagged"),
    ContactField_changed("contact.field_changed"),
    AutomationEnrolled("automation.enrolled"),
    AutomationCompleted("automation.completed"),
    AutomationGoal_reached("automation.goal_reached"),
    AutomationExited("automation.exited"),
    AutomationFailed("automation.failed"),
    TelegramBound("telegram.bound"),
    TelegramUnbound("telegram.unbound"),
    TelegramReceived("telegram.received"),
    TelegramUnsubscribed("telegram.unsubscribed"),
    TelegramResubscribed("telegram.resubscribed"),
    SmsReceived("sms.received"),
    SmsDelivered("sms.delivered"),
    SmsUndelivered("sms.undelivered"),
    SmsConfirmed("sms.confirmed"),
    SmsUnsubscribed("sms.unsubscribed"),
    EmailEngagement_tracking_granted("email.engagement_tracking_granted"),
    EmailEngagement_tracking_denied("email.engagement_tracking_denied"),
    SmsEngagement_tracking_granted("sms.engagement_tracking_granted"),
    SmsEngagement_tracking_denied("sms.engagement_tracking_denied"),
    TelegramEngagement_tracking_granted("telegram.engagement_tracking_granted"),
    TelegramEngagement_tracking_denied("telegram.engagement_tracking_denied"),
    EmailResubscribed("email.resubscribed"),
    ContactErased("contact.erased"),
    ContactConsent_superseded("contact.consent_superseded"),
    ContactOpt_outs_carried("contact.opt_outs_carried");
    public final String value;
    SystemEventAction(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SystemEventAction forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "onsite_form.shown": return Onsite_formShown;
            case "onsite_form.closed": return Onsite_formClosed;
            case "onsite_form.clicked": return Onsite_formClicked;
            case "onsite_form.submitted": return Onsite_formSubmitted;
            case "contact.created": return ContactCreated;
            case "message.clicked": return MessageClicked;
            case "message.sent": return MessageSent;
            case "message.skipped": return MessageSkipped;
            case "message.failed": return MessageFailed;
            case "message.unconfirmed": return MessageUnconfirmed;
            case "email.delivered": return EmailDelivered;
            case "email.delayed": return EmailDelayed;
            case "email.dropped": return EmailDropped;
            case "email.opened": return EmailOpened;
            case "email.unsubscribed": return EmailUnsubscribed;
            case "email.bounced": return EmailBounced;
            case "email.complained": return EmailComplained;
            case "email.confirmed": return EmailConfirmed;
            case "contact.tagged": return ContactTagged;
            case "contact.untagged": return ContactUntagged;
            case "contact.field_changed": return ContactField_changed;
            case "automation.enrolled": return AutomationEnrolled;
            case "automation.completed": return AutomationCompleted;
            case "automation.goal_reached": return AutomationGoal_reached;
            case "automation.exited": return AutomationExited;
            case "automation.failed": return AutomationFailed;
            case "telegram.bound": return TelegramBound;
            case "telegram.unbound": return TelegramUnbound;
            case "telegram.received": return TelegramReceived;
            case "telegram.unsubscribed": return TelegramUnsubscribed;
            case "telegram.resubscribed": return TelegramResubscribed;
            case "sms.received": return SmsReceived;
            case "sms.delivered": return SmsDelivered;
            case "sms.undelivered": return SmsUndelivered;
            case "sms.confirmed": return SmsConfirmed;
            case "sms.unsubscribed": return SmsUnsubscribed;
            case "email.engagement_tracking_granted": return EmailEngagement_tracking_granted;
            case "email.engagement_tracking_denied": return EmailEngagement_tracking_denied;
            case "sms.engagement_tracking_granted": return SmsEngagement_tracking_granted;
            case "sms.engagement_tracking_denied": return SmsEngagement_tracking_denied;
            case "telegram.engagement_tracking_granted": return TelegramEngagement_tracking_granted;
            case "telegram.engagement_tracking_denied": return TelegramEngagement_tracking_denied;
            case "email.resubscribed": return EmailResubscribed;
            case "contact.erased": return ContactErased;
            case "contact.consent_superseded": return ContactConsent_superseded;
            case "contact.opt_outs_carried": return ContactOpt_outs_carried;
            default: return null;
        }
    }
}
