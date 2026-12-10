package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How a condition group combines its entries
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConditionCombinator implements ValuedEnum {
    And("and"),
    Or("or");
    public final String value;
    ConditionCombinator(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConditionCombinator forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "and": return And;
            case "or": return Or;
            default: return null;
        }
    }
}
