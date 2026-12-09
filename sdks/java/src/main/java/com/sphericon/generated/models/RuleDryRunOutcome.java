package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether a stored Event would fire a Rule, and if not, why
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum RuleDryRunOutcome implements ValuedEnum {
    Would_fire("would_fire"),
    Not_triggered("not_triggered"),
    No_contact("no_contact"),
    Machine("machine"),
    Backfill("backfill"),
    Condition_not_met("condition_not_met");
    public final String value;
    RuleDryRunOutcome(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static RuleDryRunOutcome forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "would_fire": return Would_fire;
            case "not_triggered": return Not_triggered;
            case "no_contact": return No_contact;
            case "machine": return Machine;
            case "backfill": return Backfill;
            case "condition_not_met": return Condition_not_met;
            default: return null;
        }
    }
}
