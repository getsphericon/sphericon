package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The origin of an effective Suppression transition.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SuppressionOrigin implements ValuedEnum {
    Manual("manual"),
    Provider("provider"),
    Imported("imported");
    public final String value;
    SuppressionOrigin(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SuppressionOrigin forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "manual": return Manual;
            case "provider": return Provider;
            case "imported": return Imported;
            default: return null;
        }
    }
}
