package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What exited an Enrollment before it completed.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EnrollmentExitReason implements ValuedEnum {
    Configured("configured"),
    Deactivated("deactivated"),
    Direct("direct"),
    Telegram_link("telegram_link"),
    Reply("reply"),
    Merged("merged");
    public final String value;
    EnrollmentExitReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EnrollmentExitReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "configured": return Configured;
            case "deactivated": return Deactivated;
            case "direct": return Direct;
            case "telegram_link": return Telegram_link;
            case "reply": return Reply;
            case "merged": return Merged;
            default: return null;
        }
    }
}
