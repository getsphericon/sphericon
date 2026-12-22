package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why a Contact lost a Telegram chat: the chat proved to be another Contact&apos;s by a start link (`moved`), or Telegram no longer reaches it, a deactivated user or a chat that does not exist (`gone`)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TelegramUnboundVia implements ValuedEnum {
    Moved("moved"),
    Gone("gone");
    public final String value;
    TelegramUnboundVia(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TelegramUnboundVia forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "moved": return Moved;
            case "gone": return Gone;
            default: return null;
        }
    }
}
