package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A trait of an item worth the importer&apos;s attention; the contact is stored all the same.`disposable_email`: an address at a throwaway mailbox provider. `role_email`: an address of afunction rather than a person, such as info
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public enum ContactBatchWarning implements ValuedEnum {
    Disposable_email("disposable_email"),
    Role_email("role_email"),
    Consent_time_in_future("consent_time_in_future"),
    Keys_name_two_contacts("keys_name_two_contacts"),
    Phone_consent_not_carried("phone_consent_not_carried");
    public final String value;
    ContactBatchWarning(final String value) {
        this.value = value;
    }
    @jakarta.annotation.Nonnull
    public String getValue() { return this.value; }
    @jakarta.annotation.Nullable
    public static ContactBatchWarning forValue(@jakarta.annotation.Nonnull final String searchValue) {
        Objects.requireNonNull(searchValue);
        switch(searchValue) {
            case "disposable_email": return Disposable_email;
            case "role_email": return Role_email;
            case "consent_time_in_future": return Consent_time_in_future;
            case "keys_name_two_contacts": return Keys_name_two_contacts;
            case "phone_consent_not_carried": return Phone_consent_not_carried;
            default: return null;
        }
    }
}
