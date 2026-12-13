package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where a Tracking domain is on its way to serving (ADR 0038): `pending` until the CNAME is found at the edge host with the ownership TXT beside it, `dns_verified` once both are (the edge may provision), `serving` once HTTPS on the host answers
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TrackingDomainServingState implements ValuedEnum {
    Pending("pending"),
    Dns_verified("dns_verified"),
    Serving("serving");
    public final String value;
    TrackingDomainServingState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TrackingDomainServingState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "pending": return Pending;
            case "dns_verified": return Dns_verified;
            case "serving": return Serving;
            default: return null;
        }
    }
}
