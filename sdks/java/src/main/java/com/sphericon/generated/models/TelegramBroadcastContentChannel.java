package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The Channel the content is for
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TelegramBroadcastContentChannel implements ValuedEnum {
    Telegram("telegram");
    public final String value;
    TelegramBroadcastContentChannel(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TelegramBroadcastContentChannel forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "telegram": return Telegram;
            default: return null;
        }
    }
}
