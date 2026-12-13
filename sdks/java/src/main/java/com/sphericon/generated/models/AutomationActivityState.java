package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether an automation acts: active enrolls Contacts, inactive enrolls nobody. Which version is live isthe live and draft of the automation, not this state.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AutomationActivityState implements ValuedEnum {
    Active("active"),
    Inactive("inactive");
    public final String value;
    AutomationActivityState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AutomationActivityState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "active": return Active;
            case "inactive": return Inactive;
            default: return null;
        }
    }
}
