package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum OnsiteFormSubmittedWebhookEventType implements ValuedEnum {
    Onsite_formSubmitted("onsite_form.submitted");
    public final String value;
    OnsiteFormSubmittedWebhookEventType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static OnsiteFormSubmittedWebhookEventType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "onsite_form.submitted": return Onsite_formSubmitted;
            default: return null;
        }
    }
}
