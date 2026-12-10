package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A text attribute of a Contact
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ContactAttribute implements ValuedEnum {
    Email("email"),
    Phone("phone"),
    Subject_id("subject_id"),
    First_name("first_name"),
    Last_name("last_name"),
    Time_zone("time_zone"),
    Country("country"),
    Locale("locale"),
    City("city");
    public final String value;
    ContactAttribute(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ContactAttribute forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "email": return Email;
            case "phone": return Phone;
            case "subject_id": return Subject_id;
            case "first_name": return First_name;
            case "last_name": return Last_name;
            case "time_zone": return Time_zone;
            case "country": return Country;
            case "locale": return Locale;
            case "city": return City;
            default: return null;
        }
    }
}
