package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Automation lifecycle status: active enrolls Contacts, inactive enrolls nobody
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AutomationStatus implements ValuedEnum {
    Active("active"),
    Inactive("inactive");
    public final String value;
    AutomationStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AutomationStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "active": return Active;
            case "inactive": return Inactive;
            default: return null;
        }
    }
}
