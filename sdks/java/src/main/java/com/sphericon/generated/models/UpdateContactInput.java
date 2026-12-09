package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.LocalDate;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Request body for updating a contact
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UpdateContactInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link UpdateContactInput} and sets the default values.
     */
    public UpdateContactInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link UpdateContactInput}
     */
    @jakarta.annotation.Nonnull
    public static UpdateContactInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new UpdateContactInput();
    }
    /**
     * Gets the avatar property value. https URL of the contact&apos;s photo
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAvatar() {
        return this.backingStore.get("avatar");
    }
    /**
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the birthday property value. Date of birth
     * @return a {@link LocalDate}
     */
    @jakarta.annotation.Nullable
    public LocalDate getBirthday() {
        return this.backingStore.get("birthday");
    }
    /**
     * Gets the city property value. City
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getCity() {
        return this.backingStore.get("city");
    }
    /**
     * Gets the country property value. ISO 3166-1 alpha-2 country code
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getCountry() {
        return this.backingStore.get("country");
    }
    /**
     * Gets the customFields property value. Typed custom field values keyed by the field&apos;s machine key. A new key&apos;s first value sets thefield&apos;s type: a boolean, a number, a date (an ISO string: `2026-01-15T10:00:00Z`,`2026-01-15T10:00:00` or `2026-01-15`, the last two read in the Workspace time zone) or text.Send a date without time as a `YYYY-MM-DD` string, not a JavaScript `Date`: that serializesas UTC and lands on the previous day east of UTC
     * @return a {@link UpdateContactInputCustomFields}
     */
    @jakarta.annotation.Nullable
    public UpdateContactInputCustomFields getCustomFields() {
        return this.backingStore.get("customFields");
    }
    /**
     * Gets the email property value. Email address  an alias key
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(13);
        deserializerMap.put("avatar", (n) -> { this.setAvatar(n.getStringValue()); });
        deserializerMap.put("birthday", (n) -> { this.setBirthday(n.getLocalDateValue()); });
        deserializerMap.put("city", (n) -> { this.setCity(n.getStringValue()); });
        deserializerMap.put("country", (n) -> { this.setCountry(n.getStringValue()); });
        deserializerMap.put("customFields", (n) -> { this.setCustomFields(n.getObjectValue(UpdateContactInputCustomFields::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getStringValue()); });
        deserializerMap.put("firstName", (n) -> { this.setFirstName(n.getStringValue()); });
        deserializerMap.put("lastName", (n) -> { this.setLastName(n.getStringValue()); });
        deserializerMap.put("locale", (n) -> { this.setLocale(n.getStringValue()); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getStringValue()); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getStringValue()); });
        deserializerMap.put("timeZone", (n) -> { this.setTimeZone(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the firstName property value. First name
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getFirstName() {
        return this.backingStore.get("firstName");
    }
    /**
     * Gets the lastName property value. Last name
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getLastName() {
        return this.backingStore.get("lastName");
    }
    /**
     * Gets the locale property value. BCP 47 language tag of the language the contact reads in
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getLocale() {
        return this.backingStore.get("locale");
    }
    /**
     * Gets the phone property value. Phone number  an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact&apos;s `country`; one that does not parse is refused on `phone`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the revision property value. The contact&apos;s `revision` the edit was made on (ADR 0119): the one it was read with
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the subjectId property value. The customer&apos;s own user id  an alias key
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSubjectId() {
        return this.backingStore.get("subjectId");
    }
    /**
     * Gets the timeZone property value. IANA time zone identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getTimeZone() {
        return this.backingStore.get("timeZone");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("avatar", this.getAvatar());
        writer.writeLocalDateValue("birthday", this.getBirthday());
        writer.writeStringValue("city", this.getCity());
        writer.writeStringValue("country", this.getCountry());
        writer.writeObjectValue("customFields", this.getCustomFields());
        writer.writeStringValue("email", this.getEmail());
        writer.writeStringValue("firstName", this.getFirstName());
        writer.writeStringValue("lastName", this.getLastName());
        writer.writeStringValue("locale", this.getLocale());
        writer.writeStringValue("phone", this.getPhone());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeStringValue("subjectId", this.getSubjectId());
        writer.writeStringValue("timeZone", this.getTimeZone());
    }
    /**
     * Sets the avatar property value. https URL of the contact&apos;s photo
     * @param value Value to set for the avatar property.
     */
    public void setAvatar(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("avatar", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the birthday property value. Date of birth
     * @param value Value to set for the birthday property.
     */
    public void setBirthday(@jakarta.annotation.Nullable final LocalDate value) {
        this.backingStore.set("birthday", value);
    }
    /**
     * Sets the city property value. City
     * @param value Value to set for the city property.
     */
    public void setCity(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("city", value);
    }
    /**
     * Sets the country property value. ISO 3166-1 alpha-2 country code
     * @param value Value to set for the country property.
     */
    public void setCountry(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("country", value);
    }
    /**
     * Sets the customFields property value. Typed custom field values keyed by the field&apos;s machine key. A new key&apos;s first value sets thefield&apos;s type: a boolean, a number, a date (an ISO string: `2026-01-15T10:00:00Z`,`2026-01-15T10:00:00` or `2026-01-15`, the last two read in the Workspace time zone) or text.Send a date without time as a `YYYY-MM-DD` string, not a JavaScript `Date`: that serializesas UTC and lands on the previous day east of UTC
     * @param value Value to set for the customFields property.
     */
    public void setCustomFields(@jakarta.annotation.Nullable final UpdateContactInputCustomFields value) {
        this.backingStore.set("customFields", value);
    }
    /**
     * Sets the email property value. Email address  an alias key
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the firstName property value. First name
     * @param value Value to set for the firstName property.
     */
    public void setFirstName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("firstName", value);
    }
    /**
     * Sets the lastName property value. Last name
     * @param value Value to set for the lastName property.
     */
    public void setLastName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("lastName", value);
    }
    /**
     * Sets the locale property value. BCP 47 language tag of the language the contact reads in
     * @param value Value to set for the locale property.
     */
    public void setLocale(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("locale", value);
    }
    /**
     * Sets the phone property value. Phone number  an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact&apos;s `country`; one that does not parse is refused on `phone`
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the revision property value. The contact&apos;s `revision` the edit was made on (ADR 0119): the one it was read with
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the subjectId property value. The customer&apos;s own user id  an alias key
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subjectId", value);
    }
    /**
     * Sets the timeZone property value. IANA time zone identifier
     * @param value Value to set for the timeZone property.
     */
    public void setTimeZone(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("timeZone", value);
    }
}
