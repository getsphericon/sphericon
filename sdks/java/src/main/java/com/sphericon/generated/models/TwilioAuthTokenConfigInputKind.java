package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TwilioAuthTokenConfigInputKind implements ValuedEnum {
    TwilioAuthToken("twilioAuthToken");
    public final String value;
    TwilioAuthTokenConfigInputKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TwilioAuthTokenConfigInputKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "twilioAuthToken": return TwilioAuthToken;
            default: return null;
        }
    }
}
