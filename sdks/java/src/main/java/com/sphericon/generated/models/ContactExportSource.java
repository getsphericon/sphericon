package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * How the contact first came to exist
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ContactExportSource implements ValuedEnum {
    Manual("manual"),
    Api("api"),
    Tracker("tracker"),
    Import("import"),
    Instance("instance"),
    Event_source("event_source"),
    Onsite_form("onsite_form"),
    Data_source("data_source");
    public final String value;
    ContactExportSource(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ContactExportSource forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "manual": return Manual;
            case "api": return Api;
            case "tracker": return Tracker;
            case "import": return Import;
            case "instance": return Instance;
            case "event_source": return Event_source;
            case "onsite_form": return Onsite_form;
            case "data_source": return Data_source;
            default: return null;
        }
    }
}
