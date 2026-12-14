package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * The sender that made a Test send (ADR 0256, ADR 0041)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TestSendSender implements ValuedEnum {
    System("system"),
    Integration("integration");
    public final String value;
    TestSendSender(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TestSendSender forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "system": return System;
            case "integration": return Integration;
            default: return null;
        }
    }
}
