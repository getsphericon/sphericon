package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether a Rule acts: active reacts to Events, inactive acts on nothing. Which version is live is thelive and draft of the Rule, not this state.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum RuleActivityState implements ValuedEnum {
    Active("active"),
    Inactive("inactive");
    public final String value;
    RuleActivityState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static RuleActivityState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "active": return Active;
            case "inactive": return Inactive;
            default: return null;
        }
    }
}
