package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum CreateSesEventPublishingFormInputForm implements ValuedEnum {
    EventPublishing("eventPublishing");
    public final String value;
    CreateSesEventPublishingFormInputForm(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static CreateSesEventPublishingFormInputForm forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "eventPublishing": return EventPublishing;
            default: return null;
        }
    }
}
