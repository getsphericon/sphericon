package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TwilioAuthTokenConfigKind implements ValuedEnum {
    TwilioAuthToken("twilioAuthToken");
    public final String value;
    TwilioAuthTokenConfigKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TwilioAuthTokenConfigKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "twilioAuthToken": return TwilioAuthToken;
            default: return null;
        }
    }
}
