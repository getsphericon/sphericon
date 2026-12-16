package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The structure that an Automation author may want to review before publishing (ADR 0285)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AutomationStructuralWarningCode implements ValuedEnum {
    Purchase_ending_missing("purchase_ending_missing"),
    Send_before_wait("send_before_wait"),
    Repeat_order_skipped("repeat_order_skipped");
    public final String value;
    AutomationStructuralWarningCode(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AutomationStructuralWarningCode forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "purchase_ending_missing": return Purchase_ending_missing;
            case "send_before_wait": return Send_before_wait;
            case "repeat_order_skipped": return Repeat_order_skipped;
            default: return null;
        }
    }
}
