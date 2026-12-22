package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why a read of a Sync run failed, from the app&apos;s own closed set.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SyncRunErrorCode implements ValuedEnum {
    Authorization_rejected("authorization_rejected"),
    Permission_denied("permission_denied"),
    Setup_required("setup_required"),
    Settings_rejected("settings_rejected"),
    Records_rejected("records_rejected"),
    Stream_unsupported("stream_unsupported"),
    Service_unavailable("service_unavailable");
    public final String value;
    SyncRunErrorCode(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SyncRunErrorCode forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "authorization_rejected": return Authorization_rejected;
            case "permission_denied": return Permission_denied;
            case "setup_required": return Setup_required;
            case "settings_rejected": return Settings_rejected;
            case "records_rejected": return Records_rejected;
            case "stream_unsupported": return Stream_unsupported;
            case "service_unavailable": return Service_unavailable;
            default: return null;
        }
    }
}
