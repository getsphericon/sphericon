package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why an Enrollment failed. A closed set: `invalid_body` (an HTTP step&apos;s body did not renderto valid JSON), `timeout` (no answer in time), `blocked_address` (the URL names an addressthis instance does not permit), `http_status` (a non-2xx answer, see `status`) and`network` (any other transport failure) and `execution` (another Step execution failure).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EnrollmentFailureKind implements ValuedEnum {
    Timeout("timeout"),
    Blocked_address("blocked_address"),
    Http_status("http_status"),
    Network("network"),
    Execution("execution"),
    Invalid_body("invalid_body");
    public final String value;
    EnrollmentFailureKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EnrollmentFailureKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "timeout": return Timeout;
            case "blocked_address": return Blocked_address;
            case "http_status": return Http_status;
            case "network": return Network;
            case "execution": return Execution;
            case "invalid_body": return Invalid_body;
            default: return null;
        }
    }
}
