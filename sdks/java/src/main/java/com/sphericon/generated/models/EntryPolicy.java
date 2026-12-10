package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether a contact enrolls again, after its previous enrollment ended, on a later Event or arule&apos;s enroll action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EntryPolicy implements ValuedEnum {
    Once("once"),
    Again("again");
    public final String value;
    EntryPolicy(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EntryPolicy forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "once": return Once;
            case "again": return Again;
            default: return null;
        }
    }
}
