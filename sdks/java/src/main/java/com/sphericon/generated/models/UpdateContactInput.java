package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.LocalDate;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Request body for updating a contact, a JSON Merge Patch (ADR 0222): a field it leaves out keepsits value and `null` clears it. The Contact&apos;s Revision is the request&apos;s `If-Match`, not a field.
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
     * @return a {@link ImageUrl}
     */
    @jakarta.annotation.Nullable
    public ImageUrl getAvatar() {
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
     * @return a {@link UpdateContactInputBirthday}
     */
    @jakarta.annotation.Nullable
    public UpdateContactInputBirthday getBirthday() {
        return this.backingStore.get("birthday");
    }
    /**
     * Gets the city property value. City
     * @return a {@link ContactCity}
     */
    @jakarta.annotation.Nullable
    public ContactCity getCity() {
        return this.backingStore.get("city");
    }
    /**
     * Gets the country property value. ISO 3166-1 alpha-2 country code
     * @return a {@link CountryCode}
     */
    @jakarta.annotation.Nullable
    public CountryCode getCountry() {
        return this.backingStore.get("country");
    }
    /**
     * Gets the customFields property value. Typed custom field values keyed by the field&apos;s machine key. A new key&apos;s first value sets thefield&apos;s type: a boolean, a number, a date (an ISO string: `2026-01-15T10:00:00Z`,`2026-01-15T10:00:00` or `2026-01-15`, the last two read in the Workspace time zone) or text.Send a date without time as a `YYYY-MM-DD` string, not a JavaScript `Date`: that serializesas UTC and lands on the previous day east of UTC
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getCustomFields() {
        return this.backingStore.get("customFields");
    }
    /**
     * Gets the email property value. Email address  an alias key
     * @return a {@link EmailAddress}
     */
    @jakarta.annotation.Nullable
    public EmailAddress getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(12);
        deserializerMap.put("avatar", (n) -> { this.setAvatar(n.getObjectValue(ImageUrl::createFromDiscriminatorValue)); });
        deserializerMap.put("birthday", (n) -> { this.setBirthday(n.getObjectValue(UpdateContactInputBirthday::createFromDiscriminatorValue)); });
        deserializerMap.put("city", (n) -> { this.setCity(n.getObjectValue(ContactCity::createFromDiscriminatorValue)); });
        deserializerMap.put("country", (n) -> { this.setCountry(n.getObjectValue(CountryCode::createFromDiscriminatorValue)); });
        deserializerMap.put("customFields", (n) -> { this.setCustomFields(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(EmailAddress::createFromDiscriminatorValue)); });
        deserializerMap.put("firstName", (n) -> { this.setFirstName(n.getObjectValue(UpdateContactInputFirstName::createFromDiscriminatorValue)); });
        deserializerMap.put("lastName", (n) -> { this.setLastName(n.getObjectValue(UpdateContactInputLastName::createFromDiscriminatorValue)); });
        deserializerMap.put("locale", (n) -> { this.setLocale(n.getObjectValue(LocaleTag::createFromDiscriminatorValue)); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getObjectValue(UpdateContactInputPhone::createFromDiscriminatorValue)); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getObjectValue(UpdateContactInputSubjectId::createFromDiscriminatorValue)); });
        deserializerMap.put("timeZone", (n) -> { this.setTimeZone(n.getObjectValue(TimeZoneName::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the firstName property value. First name
     * @return a {@link UpdateContactInputFirstName}
     */
    @jakarta.annotation.Nullable
    public UpdateContactInputFirstName getFirstName() {
        return this.backingStore.get("firstName");
    }
    /**
     * Gets the lastName property value. Last name
     * @return a {@link UpdateContactInputLastName}
     */
    @jakarta.annotation.Nullable
    public UpdateContactInputLastName getLastName() {
        return this.backingStore.get("lastName");
    }
    /**
     * Gets the locale property value. BCP 47 language tag of the language the contact reads in
     * @return a {@link LocaleTag}
     */
    @jakarta.annotation.Nullable
    public LocaleTag getLocale() {
        return this.backingStore.get("locale");
    }
    /**
     * Gets the phone property value. Phone number  an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact&apos;s `country`; one that does not parse is refused on `phone`
     * @return a {@link UpdateContactInputPhone}
     */
    @jakarta.annotation.Nullable
    public UpdateContactInputPhone getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the subjectId property value. The customer&apos;s own user id  an alias key
     * @return a {@link UpdateContactInputSubjectId}
     */
    @jakarta.annotation.Nullable
    public UpdateContactInputSubjectId getSubjectId() {
        return this.backingStore.get("subjectId");
    }
    /**
     * Gets the timeZone property value. IANA time zone identifier
     * @return a {@link TimeZoneName}
     */
    @jakarta.annotation.Nullable
    public TimeZoneName getTimeZone() {
        return this.backingStore.get("timeZone");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("avatar", this.getAvatar());
        writer.writeObjectValue("birthday", this.getBirthday());
        writer.writeObjectValue("city", this.getCity());
        writer.writeObjectValue("country", this.getCountry());
        writer.writeObjectValue("customFields", this.getCustomFields());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeObjectValue("firstName", this.getFirstName());
        writer.writeObjectValue("lastName", this.getLastName());
        writer.writeObjectValue("locale", this.getLocale());
        writer.writeObjectValue("phone", this.getPhone());
        writer.writeObjectValue("subjectId", this.getSubjectId());
        writer.writeObjectValue("timeZone", this.getTimeZone());
    }
    /**
     * Sets the avatar property value. https URL of the contact&apos;s photo
     * @param value Value to set for the avatar property.
     */
    public void setAvatar(@jakarta.annotation.Nullable final ImageUrl value) {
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
    public void setBirthday(@jakarta.annotation.Nullable final UpdateContactInputBirthday value) {
        this.backingStore.set("birthday", value);
    }
    /**
     * Sets the city property value. City
     * @param value Value to set for the city property.
     */
    public void setCity(@jakarta.annotation.Nullable final ContactCity value) {
        this.backingStore.set("city", value);
    }
    /**
     * Sets the country property value. ISO 3166-1 alpha-2 country code
     * @param value Value to set for the country property.
     */
    public void setCountry(@jakarta.annotation.Nullable final CountryCode value) {
        this.backingStore.set("country", value);
    }
    /**
     * Sets the customFields property value. Typed custom field values keyed by the field&apos;s machine key. A new key&apos;s first value sets thefield&apos;s type: a boolean, a number, a date (an ISO string: `2026-01-15T10:00:00Z`,`2026-01-15T10:00:00` or `2026-01-15`, the last two read in the Workspace time zone) or text.Send a date without time as a `YYYY-MM-DD` string, not a JavaScript `Date`: that serializesas UTC and lands on the previous day east of UTC
     * @param value Value to set for the customFields property.
     */
    public void setCustomFields(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("customFields", value);
    }
    /**
     * Sets the email property value. Email address  an alias key
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final EmailAddress value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the firstName property value. First name
     * @param value Value to set for the firstName property.
     */
    public void setFirstName(@jakarta.annotation.Nullable final UpdateContactInputFirstName value) {
        this.backingStore.set("firstName", value);
    }
    /**
     * Sets the lastName property value. Last name
     * @param value Value to set for the lastName property.
     */
    public void setLastName(@jakarta.annotation.Nullable final UpdateContactInputLastName value) {
        this.backingStore.set("lastName", value);
    }
    /**
     * Sets the locale property value. BCP 47 language tag of the language the contact reads in
     * @param value Value to set for the locale property.
     */
    public void setLocale(@jakarta.annotation.Nullable final LocaleTag value) {
        this.backingStore.set("locale", value);
    }
    /**
     * Sets the phone property value. Phone number  an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact&apos;s `country`; one that does not parse is refused on `phone`
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final UpdateContactInputPhone value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the subjectId property value. The customer&apos;s own user id  an alias key
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final UpdateContactInputSubjectId value) {
        this.backingStore.set("subjectId", value);
    }
    /**
     * Sets the timeZone property value. IANA time zone identifier
     * @param value Value to set for the timeZone property.
     */
    public void setTimeZone(@jakarta.annotation.Nullable final TimeZoneName value) {
        this.backingStore.set("timeZone", value);
    }
    /**
     * Composed type wrapper for classes {@link LocalDate}, {@link UpdateContactInputBirthdayMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class UpdateContactInputBirthday implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link UpdateContactInputBirthday} and sets the default values.
         */
        public UpdateContactInputBirthday() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link UpdateContactInputBirthday}
         */
        @jakarta.annotation.Nonnull
        public static UpdateContactInputBirthday createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final UpdateContactInputBirthday result = new UpdateContactInputBirthday();
            if (parseNode.getLocalDateValue() != null) {
                result.setDateOnly(parseNode.getLocalDateValue());
            } else {
                result.setUpdateContactInputBirthdayMember1(new UpdateContactInputBirthdayMember1());
            }
            return result;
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
         * Gets the DateOnly property value. Composed type representation for type {@link LocalDate}
         * @return a {@link LocalDate}
         */
        @jakarta.annotation.Nullable
        public LocalDate getDateOnly() {
            return this.backingStore.get("dateOnly");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getUpdateContactInputBirthdayMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getUpdateContactInputBirthdayMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the UpdateContactInput_birthdayMember1 property value. Composed type representation for type {@link UpdateContactInputBirthdayMember1}
         * @return a {@link UpdateContactInputBirthdayMember1}
         */
        @jakarta.annotation.Nullable
        public UpdateContactInputBirthdayMember1 getUpdateContactInputBirthdayMember1() {
            return this.backingStore.get("updateContactInputBirthdayMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getDateOnly() != null) {
                writer.writeLocalDateValue(null, this.getDateOnly());
            } else {
                writer.writeObjectValue(null, this.getUpdateContactInputBirthdayMember1());
            }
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
         * Sets the DateOnly property value. Composed type representation for type {@link LocalDate}
         * @param value Value to set for the DateOnly property.
         */
        public void setDateOnly(@jakarta.annotation.Nullable final LocalDate value) {
            this.backingStore.set("dateOnly", value);
        }
        /**
         * Sets the UpdateContactInput_birthdayMember1 property value. Composed type representation for type {@link UpdateContactInputBirthdayMember1}
         * @param value Value to set for the UpdateContactInput_birthdayMember1 property.
         */
        public void setUpdateContactInputBirthdayMember1(@jakarta.annotation.Nullable final UpdateContactInputBirthdayMember1 value) {
            this.backingStore.set("updateContactInputBirthdayMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link UpdateContactInputFirstNameMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class UpdateContactInputFirstName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link UpdateContactInputFirstName} and sets the default values.
         */
        public UpdateContactInputFirstName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link UpdateContactInputFirstName}
         */
        @jakarta.annotation.Nonnull
        public static UpdateContactInputFirstName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final UpdateContactInputFirstName result = new UpdateContactInputFirstName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setUpdateContactInputFirstNameMember1(new UpdateContactInputFirstNameMember1());
            }
            return result;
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
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getUpdateContactInputFirstNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getUpdateContactInputFirstNameMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Gets the UpdateContactInput_firstNameMember1 property value. Composed type representation for type {@link UpdateContactInputFirstNameMember1}
         * @return a {@link UpdateContactInputFirstNameMember1}
         */
        @jakarta.annotation.Nullable
        public UpdateContactInputFirstNameMember1 getUpdateContactInputFirstNameMember1() {
            return this.backingStore.get("updateContactInputFirstNameMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getUpdateContactInputFirstNameMember1());
            }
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
        /**
         * Sets the UpdateContactInput_firstNameMember1 property value. Composed type representation for type {@link UpdateContactInputFirstNameMember1}
         * @param value Value to set for the UpdateContactInput_firstNameMember1 property.
         */
        public void setUpdateContactInputFirstNameMember1(@jakarta.annotation.Nullable final UpdateContactInputFirstNameMember1 value) {
            this.backingStore.set("updateContactInputFirstNameMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link UpdateContactInputLastNameMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class UpdateContactInputLastName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link UpdateContactInputLastName} and sets the default values.
         */
        public UpdateContactInputLastName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link UpdateContactInputLastName}
         */
        @jakarta.annotation.Nonnull
        public static UpdateContactInputLastName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final UpdateContactInputLastName result = new UpdateContactInputLastName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setUpdateContactInputLastNameMember1(new UpdateContactInputLastNameMember1());
            }
            return result;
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
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getUpdateContactInputLastNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getUpdateContactInputLastNameMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Gets the UpdateContactInput_lastNameMember1 property value. Composed type representation for type {@link UpdateContactInputLastNameMember1}
         * @return a {@link UpdateContactInputLastNameMember1}
         */
        @jakarta.annotation.Nullable
        public UpdateContactInputLastNameMember1 getUpdateContactInputLastNameMember1() {
            return this.backingStore.get("updateContactInputLastNameMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getUpdateContactInputLastNameMember1());
            }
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
        /**
         * Sets the UpdateContactInput_lastNameMember1 property value. Composed type representation for type {@link UpdateContactInputLastNameMember1}
         * @param value Value to set for the UpdateContactInput_lastNameMember1 property.
         */
        public void setUpdateContactInputLastNameMember1(@jakarta.annotation.Nullable final UpdateContactInputLastNameMember1 value) {
            this.backingStore.set("updateContactInputLastNameMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link UpdateContactInputPhoneMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class UpdateContactInputPhone implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link UpdateContactInputPhone} and sets the default values.
         */
        public UpdateContactInputPhone() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link UpdateContactInputPhone}
         */
        @jakarta.annotation.Nonnull
        public static UpdateContactInputPhone createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final UpdateContactInputPhone result = new UpdateContactInputPhone();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setUpdateContactInputPhoneMember1(new UpdateContactInputPhoneMember1());
            }
            return result;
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
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getUpdateContactInputPhoneMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getUpdateContactInputPhoneMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Gets the UpdateContactInput_phoneMember1 property value. Composed type representation for type {@link UpdateContactInputPhoneMember1}
         * @return a {@link UpdateContactInputPhoneMember1}
         */
        @jakarta.annotation.Nullable
        public UpdateContactInputPhoneMember1 getUpdateContactInputPhoneMember1() {
            return this.backingStore.get("updateContactInputPhoneMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getUpdateContactInputPhoneMember1());
            }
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
        /**
         * Sets the UpdateContactInput_phoneMember1 property value. Composed type representation for type {@link UpdateContactInputPhoneMember1}
         * @param value Value to set for the UpdateContactInput_phoneMember1 property.
         */
        public void setUpdateContactInputPhoneMember1(@jakarta.annotation.Nullable final UpdateContactInputPhoneMember1 value) {
            this.backingStore.set("updateContactInputPhoneMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link UpdateContactInputSubjectIdMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class UpdateContactInputSubjectId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link UpdateContactInputSubjectId} and sets the default values.
         */
        public UpdateContactInputSubjectId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link UpdateContactInputSubjectId}
         */
        @jakarta.annotation.Nonnull
        public static UpdateContactInputSubjectId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final UpdateContactInputSubjectId result = new UpdateContactInputSubjectId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setUpdateContactInputSubjectIdMember1(new UpdateContactInputSubjectIdMember1());
            }
            return result;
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
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getUpdateContactInputSubjectIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getUpdateContactInputSubjectIdMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the string property value. Composed type representation for type {@link String}
         * @return a {@link String}
         */
        @jakarta.annotation.Nullable
        public String getString() {
            return this.backingStore.get("string");
        }
        /**
         * Gets the UpdateContactInput_subjectIdMember1 property value. Composed type representation for type {@link UpdateContactInputSubjectIdMember1}
         * @return a {@link UpdateContactInputSubjectIdMember1}
         */
        @jakarta.annotation.Nullable
        public UpdateContactInputSubjectIdMember1 getUpdateContactInputSubjectIdMember1() {
            return this.backingStore.get("updateContactInputSubjectIdMember1");
        }
        /**
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getUpdateContactInputSubjectIdMember1());
            }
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
        /**
         * Sets the UpdateContactInput_subjectIdMember1 property value. Composed type representation for type {@link UpdateContactInputSubjectIdMember1}
         * @param value Value to set for the UpdateContactInput_subjectIdMember1 property.
         */
        public void setUpdateContactInputSubjectIdMember1(@jakarta.annotation.Nullable final UpdateContactInputSubjectIdMember1 value) {
            this.backingStore.set("updateContactInputSubjectIdMember1", value);
        }
    }
}
