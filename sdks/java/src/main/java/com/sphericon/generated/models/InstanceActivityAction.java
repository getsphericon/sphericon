package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Instance activity actions recorded in the Workspace selected by Staff.Only the Instance can write these actions. They enter the Activity Workspace as ordinaryEvents and pass through its usual Rule, Automation and Webhook checks.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum InstanceActivityAction implements ValuedEnum {
    Instance_activitySignup_started("instance_activity.signup_started"),
    Instance_activityEmail_confirmed("instance_activity.email_confirmed"),
    Instance_activityWorkspace_created("instance_activity.workspace_created"),
    Instance_activitySending_domain_verified("instance_activity.sending_domain_verified"),
    Instance_activityAutomation_created("instance_activity.automation_created"),
    Instance_activityAutomation_published("instance_activity.automation_published"),
    Instance_activityBroadcast_created("instance_activity.broadcast_created"),
    Instance_activityBroadcast_sending_started("instance_activity.broadcast_sending_started");
    public final String value;
    InstanceActivityAction(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static InstanceActivityAction forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "instance_activity.signup_started": return Instance_activitySignup_started;
            case "instance_activity.email_confirmed": return Instance_activityEmail_confirmed;
            case "instance_activity.workspace_created": return Instance_activityWorkspace_created;
            case "instance_activity.sending_domain_verified": return Instance_activitySending_domain_verified;
            case "instance_activity.automation_created": return Instance_activityAutomation_created;
            case "instance_activity.automation_published": return Instance_activityAutomation_published;
            case "instance_activity.broadcast_created": return Instance_activityBroadcast_created;
            case "instance_activity.broadcast_sending_started": return Instance_activityBroadcast_sending_started;
            default: return null;
        }
    }
}
