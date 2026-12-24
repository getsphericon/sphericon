package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * What a property of an Event held, in the words of the tests a Condition or an Event filter has for it
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum EventPropertyType implements ValuedEnum {
    Text("text"),
    Number("number"),
    Boolean("boolean"),
    List("list"),
    Object("object"),
    Null("null");
    public final String value;
    EventPropertyType(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static EventPropertyType forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "text": return Text;
            case "number": return Number;
            case "boolean": return Boolean;
            case "list": return List;
            case "object": return Object;
            case "null": return Null;
            default: return null;
        }
    }
}
