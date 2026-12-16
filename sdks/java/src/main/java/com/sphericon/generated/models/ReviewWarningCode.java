package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a review warns of (ADR 0272)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ReviewWarningCode implements ValuedEnum {
    Content("content"),
    Send_cap("send_cap"),
    Volume_jump("volume_jump");
    public final String value;
    ReviewWarningCode(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ReviewWarningCode forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "content": return Content;
            case "send_cap": return Send_cap;
            case "volume_jump": return Volume_jump;
            default: return null;
        }
    }
}
