package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ContactCoreField implements ValuedEnum {
    FirstName("firstName"),
    LastName("lastName"),
    TimeZone("timeZone"),
    Country("country"),
    Locale("locale"),
    Birthday("birthday"),
    City("city"),
    Avatar("avatar");
    public final String value;
    ContactCoreField(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ContactCoreField forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "firstName": return FirstName;
            case "lastName": return LastName;
            case "timeZone": return TimeZone;
            case "country": return Country;
            case "locale": return Locale;
            case "birthday": return Birthday;
            case "city": return City;
            case "avatar": return Avatar;
            default: return null;
        }
    }
}
