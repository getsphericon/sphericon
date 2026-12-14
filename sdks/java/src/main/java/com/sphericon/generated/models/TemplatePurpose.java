package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What an email Template is for, chosen when it is created and never changed (ADR 0255)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum TemplatePurpose implements ValuedEnum {
    Marketing("marketing"),
    Transactional("transactional");
    public final String value;
    TemplatePurpose(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static TemplatePurpose forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "marketing": return Marketing;
            case "transactional": return Transactional;
            default: return null;
        }
    }
}
