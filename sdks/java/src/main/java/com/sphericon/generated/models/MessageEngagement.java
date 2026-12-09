package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a test of an Enrollment&apos;s own message asks of it: that it was opened (an email Step&apos;smessage only) or clicked
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MessageEngagement implements ValuedEnum {
    Opened("opened"),
    Clicked("clicked");
    public final String value;
    MessageEngagement(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MessageEngagement forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "opened": return Opened;
            case "clicked": return Clicked;
            default: return null;
        }
    }
}
