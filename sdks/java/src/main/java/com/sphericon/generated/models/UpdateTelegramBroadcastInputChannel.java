package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The broadcast&apos;s Channel, which an update cannot change: another is refused with 400
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum UpdateTelegramBroadcastInputChannel implements ValuedEnum {
    Telegram("telegram");
    public final String value;
    UpdateTelegramBroadcastInputChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static UpdateTelegramBroadcastInputChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "telegram": return Telegram;
            default: return null;
        }
    }
}
