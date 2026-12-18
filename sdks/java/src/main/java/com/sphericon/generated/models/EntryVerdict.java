package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What an Enroll step did with the entry into its target: enrolled the Contact, or skipped the entry(the step&apos;s skip reason says why).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EntryVerdict implements ValuedEnum {
    Enrolled("enrolled"),
    Skipped("skipped");
    public final String value;
    EntryVerdict(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EntryVerdict forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "enrolled": return Enrolled;
            case "skipped": return Skipped;
            default: return null;
        }
    }
}
