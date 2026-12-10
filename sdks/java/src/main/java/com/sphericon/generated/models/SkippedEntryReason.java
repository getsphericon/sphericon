package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why the entry was skipped
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SkippedEntryReason implements ValuedEnum {
    No_enrollment_key("no_enrollment_key"),
    Cycle("cycle"),
    Active_enrollment("active_enrollment"),
    Once("once"),
    Cooldown("cooldown"),
    Enrollment_ceiling("enrollment_ceiling"),
    Missed("missed"),
    Send_locked("send_locked");
    public final String value;
    SkippedEntryReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SkippedEntryReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "no_enrollment_key": return No_enrollment_key;
            case "cycle": return Cycle;
            case "active_enrollment": return Active_enrollment;
            case "once": return Once;
            case "cooldown": return Cooldown;
            case "enrollment_ceiling": return Enrollment_ceiling;
            case "missed": return Missed;
            case "send_locked": return Send_locked;
            default: return null;
        }
    }
}
