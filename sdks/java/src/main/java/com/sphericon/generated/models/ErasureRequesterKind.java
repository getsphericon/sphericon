package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Who requested an Erasure
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ErasureRequesterKind implements ValuedEnum {
    User("user"),
    Api_token("api_token");
    public final String value;
    ErasureRequesterKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ErasureRequesterKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "user": return User;
            case "api_token": return Api_token;
            default: return null;
        }
    }
}
