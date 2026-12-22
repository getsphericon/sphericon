package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EmailEngagementTrackingDeniedWebhookEventType implements ValuedEnum {
    EmailEngagement_tracking_denied("email.engagement_tracking_denied");
    public final String value;
    EmailEngagementTrackingDeniedWebhookEventType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EmailEngagementTrackingDeniedWebhookEventType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email.engagement_tracking_denied": return EmailEngagement_tracking_denied;
            default: return null;
        }
    }
}
