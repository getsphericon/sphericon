package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum RecordOptOutActionInputType implements ValuedEnum {
    Record_opt_out("record_opt_out");
    public final String value;
    RecordOptOutActionInputType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static RecordOptOutActionInputType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "record_opt_out": return Record_opt_out;
            default: return null;
        }
    }
}
