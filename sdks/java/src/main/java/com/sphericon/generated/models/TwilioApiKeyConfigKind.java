package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TwilioApiKeyConfigKind implements ValuedEnum {
    TwilioApiKey("twilioApiKey");
    public final String value;
    TwilioApiKeyConfigKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TwilioApiKeyConfigKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "twilioApiKey": return TwilioApiKey;
            default: return null;
        }
    }
}
