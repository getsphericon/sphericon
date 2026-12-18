package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * An available System action that can fire a Rule on at least one Channel.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum RuleTriggerAction implements ValuedEnum {
    AutomationCompleted("automation.completed"),
    AutomationEnrolled("automation.enrolled"),
    AutomationExited("automation.exited"),
    AutomationGoal_reached("automation.goal_reached"),
    ContactCreated("contact.created"),
    ContactField_changed("contact.field_changed"),
    ContactTagged("contact.tagged"),
    ContactUntagged("contact.untagged"),
    EmailClicked("email.clicked"),
    EmailEngagement_tracking_denied("email.engagement_tracking_denied"),
    EmailEngagement_tracking_granted("email.engagement_tracking_granted"),
    EmailOpened("email.opened"),
    EmailResubscribed("email.resubscribed"),
    EmailUnsubscribed("email.unsubscribed"),
    MarketingConfirmed("marketing.confirmed"),
    Onsite_formSubmitted("onsite_form.submitted"),
    SmsClicked("sms.clicked"),
    SmsConfirmed("sms.confirmed"),
    SmsDelivered("sms.delivered"),
    SmsEngagement_tracking_denied("sms.engagement_tracking_denied"),
    SmsEngagement_tracking_granted("sms.engagement_tracking_granted"),
    SmsReceived("sms.received"),
    SmsUndelivered("sms.undelivered"),
    SmsUnsubscribed("sms.unsubscribed"),
    TelegramBound("telegram.bound"),
    TelegramClicked("telegram.clicked"),
    TelegramEngagement_tracking_denied("telegram.engagement_tracking_denied"),
    TelegramEngagement_tracking_granted("telegram.engagement_tracking_granted"),
    TelegramReceived("telegram.received"),
    TelegramResubscribed("telegram.resubscribed"),
    TelegramUnbound("telegram.unbound"),
    TelegramUnsubscribed("telegram.unsubscribed");
    public final String value;
    RuleTriggerAction(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static RuleTriggerAction forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "automation.completed": return AutomationCompleted;
            case "automation.enrolled": return AutomationEnrolled;
            case "automation.exited": return AutomationExited;
            case "automation.goal_reached": return AutomationGoal_reached;
            case "contact.created": return ContactCreated;
            case "contact.field_changed": return ContactField_changed;
            case "contact.tagged": return ContactTagged;
            case "contact.untagged": return ContactUntagged;
            case "email.clicked": return EmailClicked;
            case "email.engagement_tracking_denied": return EmailEngagement_tracking_denied;
            case "email.engagement_tracking_granted": return EmailEngagement_tracking_granted;
            case "email.opened": return EmailOpened;
            case "email.resubscribed": return EmailResubscribed;
            case "email.unsubscribed": return EmailUnsubscribed;
            case "marketing.confirmed": return MarketingConfirmed;
            case "onsite_form.submitted": return Onsite_formSubmitted;
            case "sms.clicked": return SmsClicked;
            case "sms.confirmed": return SmsConfirmed;
            case "sms.delivered": return SmsDelivered;
            case "sms.engagement_tracking_denied": return SmsEngagement_tracking_denied;
            case "sms.engagement_tracking_granted": return SmsEngagement_tracking_granted;
            case "sms.received": return SmsReceived;
            case "sms.undelivered": return SmsUndelivered;
            case "sms.unsubscribed": return SmsUnsubscribed;
            case "telegram.bound": return TelegramBound;
            case "telegram.clicked": return TelegramClicked;
            case "telegram.engagement_tracking_denied": return TelegramEngagement_tracking_denied;
            case "telegram.engagement_tracking_granted": return TelegramEngagement_tracking_granted;
            case "telegram.received": return TelegramReceived;
            case "telegram.resubscribed": return TelegramResubscribed;
            case "telegram.unbound": return TelegramUnbound;
            case "telegram.unsubscribed": return TelegramUnsubscribed;
            default: return null;
        }
    }
}
