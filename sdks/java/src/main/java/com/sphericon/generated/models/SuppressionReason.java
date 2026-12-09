package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why a destination is on the suppression (do-not-send) list. An Unsubscribe is not asuppression: it is a separate, per-source opt-out.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SuppressionReason implements ValuedEnum {
    Bounce("bounce"),
    Soft_bounce_run("soft_bounce_run"),
    Complaint("complaint"),
    Manual("manual");
    public final String value;
    SuppressionReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SuppressionReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "bounce": return Bounce;
            case "soft_bounce_run": return Soft_bounce_run;
            case "complaint": return Complaint;
            case "manual": return Manual;
            default: return null;
        }
    }
}
