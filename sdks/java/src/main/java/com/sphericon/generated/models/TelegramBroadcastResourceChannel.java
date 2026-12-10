package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The Channel the broadcast sends on, fixed when it was created
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TelegramBroadcastResourceChannel implements ValuedEnum {
    Telegram("telegram");
    public final String value;
    TelegramBroadcastResourceChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TelegramBroadcastResourceChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "telegram": return Telegram;
            default: return null;
        }
    }
}
