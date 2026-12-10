package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Whether a confirmation email is on its way or the address is confirmed already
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
