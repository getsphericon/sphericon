package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConnectedTelegramConfigKind implements ValuedEnum {
    ConnectedTelegram("connectedTelegram");
    public final String value;
    ConnectedTelegramConfigKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConnectedTelegramConfigKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "connectedTelegram": return ConnectedTelegram;
            default: return null;
        }
    }
}
