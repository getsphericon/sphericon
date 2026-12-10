package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * created or updated on success; failed when the item was rejected
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ContactBatchStatus implements ValuedEnum {
    Created("created"),
    Updated("updated"),
    Failed("failed");
    public final String value;
    ContactBatchStatus(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ContactBatchStatus forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "created": return Created;
            case "updated": return Updated;
            case "failed": return Failed;
            default: return null;
        }
    }
}
