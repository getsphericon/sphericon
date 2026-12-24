package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a Provider serves, as the catalog groups it.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProviderCategory implements ValuedEnum {
    Messaging("messaging"),
    Sms("sms"),
    Email("email"),
    Chat("chat"),
    Commerce("commerce"),
    Crm("crm"),
    Advertising("advertising"),
    EventSources("eventSources");
    public final String value;
    ProviderCategory(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ProviderCategory forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "messaging": return Messaging;
            case "sms": return Sms;
            case "email": return Email;
            case "chat": return Chat;
            case "commerce": return Commerce;
            case "crm": return Crm;
            case "advertising": return Advertising;
            case "eventSources": return EventSources;
            default: return null;
        }
    }
}
