package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How a person returned to a Sending source
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConsentReturnVia implements ValuedEnum {
    Confirmation("confirmation"),
    Page("page"),
    Api("api"),
    Start("start"),
    Unblock("unblock");
    public final String value;
    ConsentReturnVia(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConsentReturnVia forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "confirmation": return Confirmation;
            case "page": return Page;
            case "api": return Api;
            case "start": return Start;
            case "unblock": return Unblock;
            default: return null;
        }
    }
}
