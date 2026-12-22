package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where a Sync run stands, or how it ended.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SyncRunResult implements ValuedEnum {
    Running("running"),
    Paused("paused"),
    Succeeded("succeeded"),
    Failed("failed"),
    Stopped("stopped");
    public final String value;
    SyncRunResult(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SyncRunResult forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "running": return Running;
            case "paused": return Paused;
            case "succeeded": return Succeeded;
            case "failed": return Failed;
            case "stopped": return Stopped;
            default: return null;
        }
    }
}
