package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Why a send is held (a Hold). A hold is reversible and not a failure: a held Broadcast keeps itsstatus and its remaining recipients send once it lifts, and an Automation&apos;s email steps wait.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum HoldReason implements ValuedEnum {
    Workspace_suspended("workspace_suspended"),
    Workspace_pending_deletion("workspace_pending_deletion"),
    Staff_hold("staff_hold"),
    No_integration("no_integration"),
    No_connection("no_connection"),
    Unverified_domain("unverified_domain"),
    Provider_stopped("provider_stopped"),
    Provider_refused("provider_refused"),
    Settings_unusable("settings_unusable"),
    High_bounces("high_bounces"),
    Content_refused("content_refused");
    public final String value;
    HoldReason(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static HoldReason forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "workspace_suspended": return Workspace_suspended;
            case "workspace_pending_deletion": return Workspace_pending_deletion;
            case "staff_hold": return Staff_hold;
            case "no_integration": return No_integration;
            case "no_connection": return No_connection;
            case "unverified_domain": return Unverified_domain;
            case "provider_stopped": return Provider_stopped;
            case "provider_refused": return Provider_refused;
            case "settings_unusable": return Settings_unusable;
            case "high_bounces": return High_bounces;
            case "content_refused": return Content_refused;
            default: return null;
        }
    }
}
