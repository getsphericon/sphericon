package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Who performed an audited change: the kinds of actor /site, /staff and /api share; the Staff consolespreads them and names one more
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AuditActorKind implements ValuedEnum {
    User("user"),
    Api_token("api_token"),
    Staff("staff"),
    System("system");
    public final String value;
    AuditActorKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AuditActorKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "user": return User;
            case "api_token": return Api_token;
            case "staff": return Staff;
            case "system": return System;
            default: return null;
        }
    }
}
