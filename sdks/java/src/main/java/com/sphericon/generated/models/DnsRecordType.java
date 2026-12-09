package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The record type (always TXT for the records we generate)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum DnsRecordType implements ValuedEnum {
    TXT("TXT");
    public final String value;
    DnsRecordType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static DnsRecordType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "TXT": return TXT;
            default: return null;
        }
    }
}
