package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What an account check found standing in the account&apos;s way.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ConnectionCheckIssue implements ValuedEnum {
    Unsupported("unsupported"),
    InvalidCredentials("invalidCredentials"),
    PermissionDenied("permissionDenied"),
    SetupRequired("setupRequired"),
    TemporarilyUnavailable("temporarilyUnavailable");
    public final String value;
    ConnectionCheckIssue(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ConnectionCheckIssue forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "unsupported": return Unsupported;
            case "invalidCredentials": return InvalidCredentials;
            case "permissionDenied": return PermissionDenied;
            case "setupRequired": return SetupRequired;
            case "temporarilyUnavailable": return TemporarilyUnavailable;
            default: return null;
        }
    }
}
