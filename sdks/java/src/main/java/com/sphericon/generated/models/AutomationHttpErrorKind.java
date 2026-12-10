package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Closed error kind of an HTTP step&apos;s body
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AutomationHttpErrorKind implements ValuedEnum {
    Invalid_body("invalid_body");
    public final String value;
    AutomationHttpErrorKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AutomationHttpErrorKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "invalid_body": return Invalid_body;
            default: return null;
        }
    }
}
