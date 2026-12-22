package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ContactOptOutsCarriedWebhookEventType implements ValuedEnum {
    ContactOpt_outs_carried("contact.opt_outs_carried");
    public final String value;
    ContactOptOutsCarriedWebhookEventType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ContactOptOutsCarriedWebhookEventType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "contact.opt_outs_carried": return ContactOpt_outs_carried;
            default: return null;
        }
    }
}
