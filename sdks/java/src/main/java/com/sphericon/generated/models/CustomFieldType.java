package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Value type: inferred from the first value, changed by an owner or admin
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum CustomFieldType implements ValuedEnum {
    String("string"),
    Number("number"),
    Bool("bool"),
    Datetime("datetime");
    public final String value;
    CustomFieldType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static CustomFieldType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "string": return String;
            case "number": return Number;
            case "bool": return Bool;
            case "datetime": return Datetime;
            default: return null;
        }
    }
}
