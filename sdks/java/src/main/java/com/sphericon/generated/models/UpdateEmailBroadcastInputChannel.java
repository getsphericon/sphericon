package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The broadcast&apos;s Channel, which an update cannot change: another is refused with 400
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum UpdateEmailBroadcastInputChannel implements ValuedEnum {
    Email("email");
    public final String value;
    UpdateEmailBroadcastInputChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static UpdateEmailBroadcastInputChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email": return Email;
            default: return null;
        }
    }
}
