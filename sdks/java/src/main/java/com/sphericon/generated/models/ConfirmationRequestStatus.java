package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What became of a Confirmation request (ADR 0013): its email is on its way (`accepted`), or the address already holds a Confirmation and gets none (`confirmed`)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConfirmationRequestStatus implements ValuedEnum {
    Accepted("accepted"),
    Confirmed("confirmed");
    public final String value;
    ConfirmationRequestStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConfirmationRequestStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "accepted": return Accepted;
            case "confirmed": return Confirmed;
            default: return null;
        }
    }
}
