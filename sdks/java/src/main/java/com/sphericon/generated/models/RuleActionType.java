package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Kind of Rule action
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum RuleActionType implements ValuedEnum {
    Apply_tag("apply_tag"),
    Remove_tag("remove_tag"),
    Enroll_automation("enroll_automation"),
    Http("http");
    public final String value;
    RuleActionType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static RuleActionType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "apply_tag": return Apply_tag;
            case "remove_tag": return Remove_tag;
            case "enroll_automation": return Enroll_automation;
            case "http": return Http;
            default: return null;
        }
    }
}
