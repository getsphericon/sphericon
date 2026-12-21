package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What the Provider does with a send while the custom MAIL FROM domain&apos;s MX record fails
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MxFailureBehavior implements ValuedEnum {
    Fall_back("fall_back"),
    Reject("reject");
    public final String value;
    MxFailureBehavior(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MxFailureBehavior forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "fall_back": return Fall_back;
            case "reject": return Reject;
            default: return null;
        }
    }
}
