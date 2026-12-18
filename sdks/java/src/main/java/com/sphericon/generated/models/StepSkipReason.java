package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why a Step is skipped: a send&apos;s reasons (SkippedReason&apos;s, under the same values), an Enroll step&apos;s, a Set field step&apos;s and a Notify step&apos;s.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum StepSkipReason implements ValuedEnum {
    Suppressed("suppressed"),
    Unsubscribed_everything("unsubscribed_everything"),
    Unsubscribed_source("unsubscribed_source"),
    Control_group("control_group"),
    Unconfirmed("unconfirmed"),
    No_destination("no_destination"),
    Contact_erased("contact_erased"),
    No_local_time("no_local_time"),
    Frequency_cap("frequency_cap"),
    No_enrollment_key("no_enrollment_key"),
    Cycle("cycle"),
    Active_enrollment("active_enrollment"),
    Once("once"),
    Cooldown("cooldown"),
    Enrollment_ceiling("enrollment_ceiling"),
    Inactive_target("inactive_target"),
    Date_trigger("date_trigger"),
    No_property("no_property"),
    Type_mismatch("type_mismatch"),
    No_field("no_field"),
    No_members("no_members"),
    No_system_sender("no_system_sender"),
    Notify_cap("notify_cap"),
    Render_failed("render_failed");
    public final String value;
    StepSkipReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static StepSkipReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "suppressed": return Suppressed;
            case "unsubscribed_everything": return Unsubscribed_everything;
            case "unsubscribed_source": return Unsubscribed_source;
            case "control_group": return Control_group;
            case "unconfirmed": return Unconfirmed;
            case "no_destination": return No_destination;
            case "contact_erased": return Contact_erased;
            case "no_local_time": return No_local_time;
            case "frequency_cap": return Frequency_cap;
            case "no_enrollment_key": return No_enrollment_key;
            case "cycle": return Cycle;
            case "active_enrollment": return Active_enrollment;
            case "once": return Once;
            case "cooldown": return Cooldown;
            case "enrollment_ceiling": return Enrollment_ceiling;
            case "inactive_target": return Inactive_target;
            case "date_trigger": return Date_trigger;
            case "no_property": return No_property;
            case "type_mismatch": return Type_mismatch;
            case "no_field": return No_field;
            case "no_members": return No_members;
            case "no_system_sender": return No_system_sender;
            case "notify_cap": return Notify_cap;
            case "render_failed": return Render_failed;
            default: return null;
        }
    }
}
