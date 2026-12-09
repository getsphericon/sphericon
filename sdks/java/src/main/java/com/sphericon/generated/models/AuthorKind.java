package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What wrote a change to an authored object (ADR 0132)
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum AuthorKind implements ValuedEnum {
    User("user"),
    Api_token("api_token"),
    Agent_connection("agent_connection");
    public final String value;
    AuthorKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static AuthorKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "user": return User;
            case "api_token": return Api_token;
            case "agent_connection": return Agent_connection;
            default: return null;
        }
    }
}
