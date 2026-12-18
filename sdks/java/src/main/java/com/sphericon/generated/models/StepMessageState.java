package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where a send Step&apos;s message is: claimed and unanswered (`pending`), accepted by the provider(`sent`), skipped (`skipped`, see `skipReason`), refused or failed (`failed`, see `failure`), orleft with its acceptance unknown (`unconfirmed`).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum StepMessageState implements ValuedEnum {
    Pending("pending"),
    Sent("sent"),
    Skipped("skipped"),
    Failed("failed"),
    Unconfirmed("unconfirmed");
    public final String value;
    StepMessageState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static StepMessageState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "pending": return Pending;
            case "sent": return Sent;
            case "skipped": return Skipped;
            case "failed": return Failed;
            case "unconfirmed": return Unconfirmed;
            default: return null;
        }
    }
}
