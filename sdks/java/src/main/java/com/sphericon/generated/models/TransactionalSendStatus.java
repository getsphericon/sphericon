package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Outcome of a transactional send
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TransactionalSendStatus implements ValuedEnum {
    Sent("sent"),
    Suppressed("suppressed");
    public final String value;
    TransactionalSendStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TransactionalSendStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "sent": return Sent;
            case "suppressed": return Suppressed;
            default: return null;
        }
    }
}
