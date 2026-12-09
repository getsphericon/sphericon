package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What happens to sending now; the list orders items by it, most urgent first. A closed set:`blocked` (some mail does not go out at all), `degraded` (mail goes out later, in part or atrisk) and `notice` (sending is not hurt now: something failed or switched itself off).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AttentionSeverity implements ValuedEnum {
    Blocked("blocked"),
    Degraded("degraded"),
    Notice("notice");
    public final String value;
    AttentionSeverity(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AttentionSeverity forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "blocked": return Blocked;
            case "degraded": return Degraded;
            case "notice": return Notice;
            default: return null;
        }
    }
}
