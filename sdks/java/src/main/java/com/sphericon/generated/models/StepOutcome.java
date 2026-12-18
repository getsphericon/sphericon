package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How the Enrollment left a Step: it did it (`done`), skipped it (`skipped`, see `skipReason`), orwent down a path of its fork (`path`, see `pathId`).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum StepOutcome implements ValuedEnum {
    Done("done"),
    Skipped("skipped"),
    Path("path");
    public final String value;
    StepOutcome(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static StepOutcome forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "done": return Done;
            case "skipped": return Skipped;
            case "path": return Path;
            default: return null;
        }
    }
}
