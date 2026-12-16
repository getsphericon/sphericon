package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The editor setting associated with a structural warning
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AutomationWarningSetting implements ValuedEnum {
    ExitEvents("exitEvents"),
    EntryPolicy("entryPolicy");
    public final String value;
    AutomationWarningSetting(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AutomationWarningSetting forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "exitEvents": return ExitEvents;
            case "entryPolicy": return EntryPolicy;
            default: return null;
        }
    }
}
