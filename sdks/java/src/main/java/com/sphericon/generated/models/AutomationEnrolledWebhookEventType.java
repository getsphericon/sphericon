package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AutomationEnrolledWebhookEventType implements ValuedEnum {
    AutomationEnrolled("automation.enrolled");
    public final String value;
    AutomationEnrolledWebhookEventType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AutomationEnrolledWebhookEventType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "automation.enrolled": return AutomationEnrolled;
            default: return null;
        }
    }
}
