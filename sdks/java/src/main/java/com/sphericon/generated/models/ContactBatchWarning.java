package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ValuedEnum;
import java.util.Objects;

/**
 * A trait of an item worth the importer&apos;s attention; the contact is stored all the same.`disposable_email`: an address at a throwaway mailbox provider. `role_email`: an address of afunction rather than a person, such as `info@` or `sales@`. `consent_time_in_future`: a consent&apos;s`occurredAt` was in the future, so it was dropped and the consent recorded as given now.`keys_name_two_contacts`: the item&apos;s new `email` or `phone` is held by another contact, so it wasleft out and the contact keeps its own. `phone_consent_not_carried`: the item replaced a `phone`that had a confirmation and the new number has none, so consent to texts did not move with it andtexts to the contact stop until the new number is confirmed; the item is written, and the oldnumber keeps its confirmation. To avoid it, send `smsConsent` with the new number, or ask theperson to confirm it. A changed `email` raises no such warning.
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
