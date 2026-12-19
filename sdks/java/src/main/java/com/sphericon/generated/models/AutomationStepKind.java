package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A Step&apos;s kind: its `type` in the automation.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AutomationStepKind implements ValuedEnum {
    Apply_tag("apply_tag"),
    Remove_tag("remove_tag"),
    Enroll("enroll"),
    Http("http"),
    Notify("notify"),
    Set_field("set_field"),
    Record_opt_out("record_opt_out"),
    Email("email"),
    Telegram("telegram"),
    Sms("sms"),
    Wait("wait"),
    Wait_until("wait_until"),
    End("end"),
    Branch("branch"),
    Split("split"),
    Wait_for_event("wait_for_event");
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
            case "apply_tag": return Apply_tag;
            case "remove_tag": return Remove_tag;
            case "enroll": return Enroll;
            case "http": return Http;
            case "notify": return Notify;
            case "set_field": return Set_field;
            case "record_opt_out": return Record_opt_out;
            case "email": return Email;
            case "telegram": return Telegram;
            case "sms": return Sms;
            case "wait": return Wait;
            case "wait_until": return Wait_until;
            case "end": return End;
            case "branch": return Branch;
            case "split": return Split;
            case "wait_for_event": return Wait_for_event;
            default: return null;
        }
    }
}
