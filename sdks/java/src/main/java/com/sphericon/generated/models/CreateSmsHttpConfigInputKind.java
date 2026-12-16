package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum CreateSmsHttpConfigInputKind implements ValuedEnum {
    SmsHttp("smsHttp");
    public final String value;
    CreateSmsHttpConfigInputKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static CreateSmsHttpConfigInputKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "smsHttp": return SmsHttp;
            default: return null;
        }
    }
}
