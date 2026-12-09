package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why an HTTP step kept no body of a 2xx response (ADR 0161): it was not JSON (or held a NULcharacter, which cannot be stored), it was JSON but not an object, or it weighed more than anEvent&apos;s properties may (32 KiB).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum HttpBodyDropped implements ValuedEnum {
    Not_json("not_json"),
    Not_object("not_object"),
    Too_large("too_large");
    public final String value;
    HttpBodyDropped(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static HttpBodyDropped forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "not_json": return Not_json;
            case "not_object": return Not_object;
            case "too_large": return Too_large;
            default: return null;
        }
    }
}
