package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What the actor acted with; a Personal token and an Agent connection act as their User
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AuditCredentialKind implements ValuedEnum {
    Session("session"),
    Personal_token("personal_token"),
    Agent_connection("agent_connection"),
    Api_token("api_token");
    public final String value;
    AuditCredentialKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AuditCredentialKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "session": return Session;
            case "personal_token": return Personal_token;
            case "agent_connection": return Agent_connection;
            case "api_token": return Api_token;
            default: return null;
        }
    }
}
