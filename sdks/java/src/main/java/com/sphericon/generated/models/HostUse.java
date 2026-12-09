package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What uses a host: a message&apos;s link or image, or an HTTP call
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum HostUse implements ValuedEnum {
    Link("link"),
    Image("image"),
    Http("http");
    public final String value;
    HostUse(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static HostUse forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "link": return Link;
            case "image": return Image;
            case "http": return Http;
            default: return null;
        }
    }
}
