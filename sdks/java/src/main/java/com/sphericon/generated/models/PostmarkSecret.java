package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The name of a secret setting of the Postmark adapter
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum PostmarkSecret implements ValuedEnum {
    Secret("secret");
    public final String value;
    PostmarkSecret(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static PostmarkSecret forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "secret": return Secret;
            default: return null;
        }
    }
}
