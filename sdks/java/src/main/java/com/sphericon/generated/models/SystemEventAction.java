package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The action of an Event that Sphericon records.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SystemEventAction implements ValuedEnum {
    Onsite_formSubmitted("onsite_form.submitted"),
    ContactCreated("contact.created"),
    EmailSent("email.sent"),
    EmailDelivered("email.delivered"),
    EmailDelayed("email.delayed"),
    EmailDropped("email.dropped"),
    EmailOpened("email.opened"),
    EmailClicked("email.clicked"),
    EmailUnsubscribed("email.unsubscribed"),
    EmailBounced("email.bounced"),
    EmailComplained("email.complained"),
    MarketingConfirmed("marketing.confirmed"),
    ContactTagged("contact.tagged"),
    ContactUntagged("contact.untagged"),
    ContactField_changed("contact.field_changed"),
    AutomationEnrolled("automation.enrolled"),
    AutomationCompleted("automation.completed"),
    AutomationGoal_reached("automation.goal_reached"),
    AutomationExited("automation.exited"),
    TelegramBound("telegram.bound"),
    TelegramUnbound("telegram.unbound"),
    TelegramReceived("telegram.received"),
    TelegramSent("telegram.sent"),
    TelegramClicked("telegram.clicked"),
    TelegramUnsubscribed("telegram.unsubscribed"),
    TelegramResubscribed("telegram.resubscribed"),
    SmsReceived("sms.received"),
    SmsSent("sms.sent"),
    SmsDelivered("sms.delivered"),
    SmsUndelivered("sms.undelivered"),
    SmsConfirmed("sms.confirmed"),
    SmsClicked("sms.clicked"),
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
            case "onsite_form.submitted": return Onsite_formSubmitted;
            case "contact.created": return ContactCreated;
            case "email.sent": return EmailSent;
            case "email.delivered": return EmailDelivered;
            case "email.delayed": return EmailDelayed;
            case "email.dropped": return EmailDropped;
            case "email.opened": return EmailOpened;
            case "email.clicked": return EmailClicked;
            case "email.unsubscribed": return EmailUnsubscribed;
            case "email.bounced": return EmailBounced;
            case "email.complained": return EmailComplained;
            case "marketing.confirmed": return MarketingConfirmed;
            case "contact.tagged": return ContactTagged;
            case "contact.untagged": return ContactUntagged;
            case "contact.field_changed": return ContactField_changed;
            case "automation.enrolled": return AutomationEnrolled;
            case "automation.completed": return AutomationCompleted;
            case "automation.goal_reached": return AutomationGoal_reached;
            case "automation.exited": return AutomationExited;
            case "telegram.bound": return TelegramBound;
            case "telegram.unbound": return TelegramUnbound;
            case "telegram.received": return TelegramReceived;
            case "telegram.sent": return TelegramSent;
            case "telegram.clicked": return TelegramClicked;
            case "telegram.unsubscribed": return TelegramUnsubscribed;
            case "telegram.resubscribed": return TelegramResubscribed;
            case "sms.received": return SmsReceived;
            case "sms.sent": return SmsSent;
            case "sms.delivered": return SmsDelivered;
            case "sms.undelivered": return SmsUndelivered;
            case "sms.confirmed": return SmsConfirmed;
            case "sms.clicked": return SmsClicked;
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
