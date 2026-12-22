package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum OnsiteFormShownWebhookEventType implements ValuedEnum {
    Onsite_formShown("onsite_form.shown");
    public final String value;
    OnsiteFormShownWebhookEventType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static OnsiteFormShownWebhookEventType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "onsite_form.shown": return Onsite_formShown;
            default: return null;
        }
    }
}
