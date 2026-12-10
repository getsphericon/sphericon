package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The Channel the broadcast sends on: `content` is email&apos;s
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum CreateEmailBroadcastInputChannel implements ValuedEnum {
    Email("email");
    public final String value;
    CreateEmailBroadcastInputChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static CreateEmailBroadcastInputChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email": return Email;
            default: return null;
        }
    }
}
