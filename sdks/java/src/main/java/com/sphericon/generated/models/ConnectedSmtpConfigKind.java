package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConnectedSmtpConfigKind implements ValuedEnum {
    ConnectedSmtp("connectedSmtp");
    public final String value;
    ConnectedSmtpConfigKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConnectedSmtpConfigKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "connectedSmtp": return ConnectedSmtp;
            default: return null;
        }
    }
}
