package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What became of a Confirmation request (ADR 0013): its email is on its way (`sent`), or the address already holds a Confirmation and gets none (`alreadyConfirmed`)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConfirmationRequestOutcome implements ValuedEnum {
    Sent("sent"),
    AlreadyConfirmed("alreadyConfirmed");
    public final String value;
    ConfirmationRequestOutcome(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConfirmationRequestOutcome forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "sent": return Sent;
            case "alreadyConfirmed": return AlreadyConfirmed;
            default: return null;
        }
    }
}
