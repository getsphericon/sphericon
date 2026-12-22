package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where a stream&apos;s import stands.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum StreamImportState implements ValuedEnum {
    Idle("idle"),
    Running("running"),
    Paused("paused"),
    Complete("complete"),
    Failed("failed");
    public final String value;
    StreamImportState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static StreamImportState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "idle": return Idle;
            case "running": return Running;
            case "paused": return Paused;
            case "complete": return Complete;
            case "failed": return Failed;
            default: return null;
        }
    }
}
