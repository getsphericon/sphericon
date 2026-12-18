package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum InstanceActivityWebhookSelectionKind implements ValuedEnum {
    InstanceActivity("instanceActivity");
    public final String value;
    InstanceActivityWebhookSelectionKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static InstanceActivityWebhookSelectionKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "instanceActivity": return InstanceActivity;
            default: return null;
        }
    }
}
