package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * Where a Contact is in an Automation
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EnrollmentProgressState implements ValuedEnum {
    Active("active"),
    Completed("completed"),
    Failed("failed"),
    Exited("exited"),
    Goal_reached("goal_reached");
    public final String value;
    EnrollmentProgressState(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EnrollmentProgressState forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "active": return Active;
            case "completed": return Completed;
            case "failed": return Failed;
            case "exited": return Exited;
            case "goal_reached": return Goal_reached;
            default: return null;
        }
    }
}
