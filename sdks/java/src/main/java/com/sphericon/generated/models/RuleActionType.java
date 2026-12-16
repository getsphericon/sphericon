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
    Enroll("enroll"),
    Http("http"),
    Notify("notify"),
    Set_field("set_field"),
    Record_opt_out("record_opt_out");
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
            case "enroll": return Enroll;
            case "http": return Http;
            case "notify": return Notify;
            case "set_field": return Set_field;
            case "record_opt_out": return Record_opt_out;
            default: return null;
        }
    }
}
