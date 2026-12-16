package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum PreviewSendVerdict implements ValuedEnum {
    Sent("sent"),
    Deferred("deferred"),
    Skipped("skipped");
    public final String value;
    PreviewSendVerdict(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static PreviewSendVerdict forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "sent": return Sent;
            case "deferred": return Deferred;
            case "skipped": return Skipped;
            default: return null;
        }
    }
}
