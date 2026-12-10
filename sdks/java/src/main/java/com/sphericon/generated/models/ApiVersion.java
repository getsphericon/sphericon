package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The version of the API the token was created at and pins (ADR 0222): a request that sends no`Sphericon-Version` is answered at it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ApiVersion implements ValuedEnum {
    TwoZeroTwoSixOneTwoOneZero("2026-12-10");
    public final String value;
    ApiVersion(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ApiVersion forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "2026-12-10": return TwoZeroTwoSixOneTwoOneZero;
            default: return null;
        }
    }
}
