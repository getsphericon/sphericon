package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A capability an installed adapter offers.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ProviderCapability implements ValuedEnum {
    EventSource("eventSource"),
    CommerceSync("commerceSync"),
    BusinessEvents("businessEvents"),
    SmsSend("smsSend"),
    DeliveryCallbacks("deliveryCallbacks"),
    SmsCallbackSetup("smsCallbackSetup"),
    TelegramBot("telegramBot"),
    EmailSend("emailSend"),
    HttpApiGuide("httpApiGuide");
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
            case "eventSource": return EventSource;
            case "commerceSync": return CommerceSync;
            case "businessEvents": return BusinessEvents;
            case "smsSend": return SmsSend;
            case "deliveryCallbacks": return DeliveryCallbacks;
            case "smsCallbackSetup": return SmsCallbackSetup;
            case "telegramBot": return TelegramBot;
            case "emailSend": return EmailSend;
            case "httpApiGuide": return HttpApiGuide;
            default: return null;
        }
    }
}
