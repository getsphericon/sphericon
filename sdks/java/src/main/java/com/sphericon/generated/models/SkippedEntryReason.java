package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why an entry into an automation was skipped, by the first entry check that refused it (ADR 0127,ADR 0165), in their order: `no_enrollment_key` (the automation has an Enrollment key and thetriggering Event lacks its property), `cycle` (the chain of events that caused it already passedthrough the automation), `active_enrollment` (the triggering Event occurred while an enrollmentof the contact for the key value was active, or one is active still), `once` (the contact had anenrollment for the key value in the automation before, under the `once` entry policy),`cooldown` (under `again`, the cooldown from the beginning of the contact&apos;s previous enrollmentfor the key value had not passed) or `enrollment_ceiling` (the keyed automation&apos;s contact had 10active enrollments, or 10 begun in a day). An occurrence of a date Trigger (ADR 0126) is skipped as`active_enrollment` (an enrollment of the contact was active at its moment), `missed` (it wasreached 24 hours late or more while its date was already set at its moment) or `send_locked` (itsdate was set through an Agent connection without mcp:send; a later write of another value without the mark maystill enroll it within 24 hours).
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SkippedEntryReason implements ValuedEnum {
    No_enrollment_key("no_enrollment_key"),
    Cycle("cycle"),
    Active_enrollment("active_enrollment"),
    Once("once"),
    Cooldown("cooldown"),
    Enrollment_ceiling("enrollment_ceiling"),
    Missed("missed"),
    Send_locked("send_locked");
    public final String value;
    SkippedEntryReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SkippedEntryReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "no_enrollment_key": return No_enrollment_key;
            case "cycle": return Cycle;
            case "active_enrollment": return Active_enrollment;
            case "once": return Once;
            case "cooldown": return Cooldown;
            case "enrollment_ceiling": return Enrollment_ceiling;
            case "missed": return Missed;
            case "send_locked": return Send_locked;
            default: return null;
        }
    }
}
