package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where a Message is in its delivery: a send Step&apos;s states (`pending`, claimed and unanswered;`sent`, accepted by the provider; `skipped`, see `skippedReason`; `failed`, see `failure`;`unconfirmed`) and the provider&apos;s reports. `unconfirmed` is final: the provider&apos;s answer nevercame, so the message may or may not have gone out; the app never sends it again, it countsagainst every send limit as a sent message does, and a client may send it again with a new`Idempotency-Key`. Open: a client accepts a value it does not know.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MessageDeliveryState implements ValuedEnum {
    Pending("pending"),
    Sent("sent"),
    Skipped("skipped"),
    Failed("failed"),
    Unconfirmed("unconfirmed"),
    Delivered("delivered"),
    Bounced("bounced"),
    Undelivered("undelivered");
    public final String value;
    MessageDeliveryState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MessageDeliveryState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "pending": return Pending;
            case "sent": return Sent;
            case "skipped": return Skipped;
            case "failed": return Failed;
            case "unconfirmed": return Unconfirmed;
            case "delivered": return Delivered;
            case "bounced": return Bounced;
            case "undelivered": return Undelivered;
            default: return null;
        }
    }
}
