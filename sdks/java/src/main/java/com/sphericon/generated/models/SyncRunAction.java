package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What to do about a failure: try again, authorize the Connection again, or wait.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SyncRunAction implements ValuedEnum {
    Retry("retry"),
    Authorize("authorize"),
    Wait("wait");
    public final String value;
    SyncRunAction(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SyncRunAction forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "retry": return Retry;
            case "authorize": return Authorize;
            case "wait": return Wait;
            default: return null;
        }
    }
}
