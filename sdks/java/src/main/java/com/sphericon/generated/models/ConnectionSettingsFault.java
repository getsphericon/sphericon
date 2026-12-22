package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why the app cannot use a Connection&apos;s stored settings (ADR 0349).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConnectionSettingsFault implements ValuedEnum {
    Unreadable("unreadable"),
    UnsupportedVersion("unsupportedVersion"),
    Invalid("invalid"),
    NotOffered("notOffered");
    public final String value;
    ConnectionSettingsFault(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConnectionSettingsFault forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "unreadable": return Unreadable;
            case "unsupportedVersion": return UnsupportedVersion;
            case "invalid": return Invalid;
            case "notOffered": return NotOffered;
            default: return null;
        }
    }
}
