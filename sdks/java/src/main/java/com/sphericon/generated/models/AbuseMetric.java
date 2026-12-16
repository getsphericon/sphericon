package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The metric of a Sending domain that is over a limit of the deliverability warning
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AbuseMetric implements ValuedEnum {
    Complaint("complaint"),
    Bounce("bounce");
    public final String value;
    AbuseMetric(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AbuseMetric forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "complaint": return Complaint;
            case "bounce": return Bounce;
            default: return null;
        }
    }
}
