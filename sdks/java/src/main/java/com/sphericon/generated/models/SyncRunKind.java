package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What started a Sync run: a Member&apos;s import, or the schedule&apos;s reconciliation.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SyncRunKind implements ValuedEnum {
    Import("import"),
    Reconciliation("reconciliation");
    public final String value;
    SyncRunKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SyncRunKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "import": return Import;
            case "reconciliation": return Reconciliation;
            default: return null;
        }
    }
}
