package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum InstanceActivityWebhookSelectionInputKind implements ValuedEnum {
    InstanceActivity("instanceActivity");
    public final String value;
    InstanceActivityWebhookSelectionInputKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static InstanceActivityWebhookSelectionInputKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "instanceActivity": return InstanceActivity;
            default: return null;
        }
    }
}
