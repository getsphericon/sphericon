package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a Sending source is: every message of the Workspace on a Channel (`everything`), all Broadcasts (`broadcasts`), one Automation (`automation`), or one Topic (`topic`, ADR 0276)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum SendingSourceKind implements ValuedEnum {
    Everything("everything"),
    Broadcasts("broadcasts"),
    Automation("automation"),
    Topic("topic");
    public final String value;
    SendingSourceKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static SendingSourceKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "everything": return Everything;
            case "broadcasts": return Broadcasts;
            case "automation": return Automation;
            case "topic": return Topic;
            default: return null;
        }
    }
}
