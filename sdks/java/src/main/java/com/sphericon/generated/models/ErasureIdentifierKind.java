package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What an Erasure request named the person by; `user_id` is the Instance erasing the Internal Contact of a deleted User
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ErasureIdentifierKind implements ValuedEnum {
    Email("email"),
    Visitor_id("visitor_id"),
    Contact_id("contact_id"),
    User_id("user_id"),
    Phone("phone");
    public final String value;
    ErasureIdentifierKind(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ErasureIdentifierKind forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email": return Email;
            case "visitor_id": return Visitor_id;
            case "contact_id": return Contact_id;
            case "user_id": return User_id;
            case "phone": return Phone;
            default: return null;
        }
    }
}
