package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The MX or SPF TXT record
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum MailFromRecordType implements ValuedEnum {
    MX("MX"),
    TXT("TXT");
    public final String value;
    MailFromRecordType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static MailFromRecordType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "MX": return MX;
            case "TXT": return TXT;
            default: return null;
        }
    }
}
