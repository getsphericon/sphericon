package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A Step&apos;s kind: its `type` in the automation.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AutomationStepKind implements ValuedEnum {
    Email("email"),
    Telegram("telegram"),
    Sms("sms"),
    Wait("wait"),
    Wait_until("wait_until"),
    Apply_tag("apply_tag"),
    Remove_tag("remove_tag"),
    Http("http"),
    End("end"),
    Branch("branch"),
    Split("split"),
    Wait_for_event("wait_for_event"),
    Enroll("enroll"),
    Set_field("set_field"),
    Notify("notify"),
    Record_opt_out("record_opt_out");
    public final String value;
    AutomationStepKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AutomationStepKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email": return Email;
            case "telegram": return Telegram;
            case "sms": return Sms;
            case "wait": return Wait;
            case "wait_until": return Wait_until;
            case "apply_tag": return Apply_tag;
            case "remove_tag": return Remove_tag;
            case "http": return Http;
            case "end": return End;
            case "branch": return Branch;
            case "split": return Split;
            case "wait_for_event": return Wait_for_event;
            case "enroll": return Enroll;
            case "set_field": return Set_field;
            case "notify": return Notify;
            case "record_opt_out": return Record_opt_out;
            default: return null;
        }
    }
}
