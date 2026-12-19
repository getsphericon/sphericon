package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How an SMS sender&apos;s callbacks reach the Integration&apos;s hook (ADR 0308).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum CallbackSetup implements ValuedEnum {
    Registered("registered"),
    Manual("manual"),
    None("none");
    public final String value;
    CallbackSetup(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static CallbackSetup forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "registered": return Registered;
            case "manual": return Manual;
            case "none": return None;
            default: return null;
        }
    }
}
