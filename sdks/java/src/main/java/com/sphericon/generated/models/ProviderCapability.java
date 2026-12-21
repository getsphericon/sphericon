package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A capability an installed adapter offers.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProviderCapability implements ValuedEnum {
    SmsSend("smsSend"),
    DeliveryCallbacks("deliveryCallbacks"),
    HookSetup("hookSetup"),
    TelegramBot("telegramBot"),
    EmailSend("emailSend");
    public final String value;
    ProviderCapability(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ProviderCapability forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "smsSend": return SmsSend;
            case "deliveryCallbacks": return DeliveryCallbacks;
            case "hookSetup": return HookSetup;
            case "telegramBot": return TelegramBot;
            case "emailSend": return EmailSend;
            default: return null;
        }
    }
}
