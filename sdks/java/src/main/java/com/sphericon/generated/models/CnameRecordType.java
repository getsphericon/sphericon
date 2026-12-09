package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The record type (always CNAME)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum CnameRecordType implements ValuedEnum {
    CNAME("CNAME");
    public final String value;
    CnameRecordType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static CnameRecordType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "CNAME": return CNAME;
            default: return null;
        }
    }
}
