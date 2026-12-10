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
 * Request body for creating a contact
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class CreateContactInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link CreateContactInput} and sets the default values.
     */
    public CreateContactInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link CreateContactInput}
     */
    @jakarta.annotation.Nonnull
    public static CreateContactInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new CreateContactInput();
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
     * @return a {@link CreateContactInputBirthday}
     */
    @jakarta.annotation.Nullable
    public CreateContactInputBirthday getBirthday() {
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
     * Gets the email property value. Email address  optional; any alias key may be absent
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
        deserializerMap.put("birthday", (n) -> { this.setBirthday(n.getObjectValue(CreateContactInputBirthday::createFromDiscriminatorValue)); });
        deserializerMap.put("city", (n) -> { this.setCity(n.getObjectValue(ContactCity::createFromDiscriminatorValue)); });
        deserializerMap.put("country", (n) -> { this.setCountry(n.getObjectValue(CountryCode::createFromDiscriminatorValue)); });
        deserializerMap.put("customFields", (n) -> { this.setCustomFields(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(EmailAddress::createFromDiscriminatorValue)); });
        deserializerMap.put("firstName", (n) -> { this.setFirstName(n.getObjectValue(CreateContactInputFirstName::createFromDiscriminatorValue)); });
        deserializerMap.put("lastName", (n) -> { this.setLastName(n.getObjectValue(CreateContactInputLastName::createFromDiscriminatorValue)); });
        deserializerMap.put("locale", (n) -> { this.setLocale(n.getObjectValue(LocaleTag::createFromDiscriminatorValue)); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getObjectValue(CreateContactInputPhone::createFromDiscriminatorValue)); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getObjectValue(CreateContactInputSubjectId::createFromDiscriminatorValue)); });
        deserializerMap.put("timeZone", (n) -> { this.setTimeZone(n.getObjectValue(TimeZoneName::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the firstName property value. First name
     * @return a {@link CreateContactInputFirstName}
     */
    @jakarta.annotation.Nullable
    public CreateContactInputFirstName getFirstName() {
        return this.backingStore.get("firstName");
    }
    /**
     * Gets the lastName property value. Last name
     * @return a {@link CreateContactInputLastName}
     */
    @jakarta.annotation.Nullable
    public CreateContactInputLastName getLastName() {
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
     * @return a {@link CreateContactInputPhone}
     */
    @jakarta.annotation.Nullable
    public CreateContactInputPhone getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the subjectId property value. The customer&apos;s own user id  an alias key
     * @return a {@link CreateContactInputSubjectId}
     */
    @jakarta.annotation.Nullable
    public CreateContactInputSubjectId getSubjectId() {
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
    public void setBirthday(@jakarta.annotation.Nullable final CreateContactInputBirthday value) {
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
     * Sets the email property value. Email address  optional; any alias key may be absent
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final EmailAddress value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the firstName property value. First name
     * @param value Value to set for the firstName property.
     */
    public void setFirstName(@jakarta.annotation.Nullable final CreateContactInputFirstName value) {
        this.backingStore.set("firstName", value);
    }
    /**
     * Sets the lastName property value. Last name
     * @param value Value to set for the lastName property.
     */
    public void setLastName(@jakarta.annotation.Nullable final CreateContactInputLastName value) {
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
    public void setPhone(@jakarta.annotation.Nullable final CreateContactInputPhone value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the subjectId property value. The customer&apos;s own user id  an alias key
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final CreateContactInputSubjectId value) {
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
     * Composed type wrapper for classes {@link CreateContactInputBirthdayMember1}, {@link LocalDate}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CreateContactInputBirthday implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CreateContactInputBirthday} and sets the default values.
         */
        public CreateContactInputBirthday() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CreateContactInputBirthday}
         */
        @jakarta.annotation.Nonnull
        public static CreateContactInputBirthday createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CreateContactInputBirthday result = new CreateContactInputBirthday();
            if (parseNode.getLocalDateValue() != null) {
                result.setDateOnly(parseNode.getLocalDateValue());
            } else {
                result.setCreateContactInputBirthdayMember1(new CreateContactInputBirthdayMember1());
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
         * Gets the CreateContactInput_birthdayMember1 property value. Composed type representation for type {@link CreateContactInputBirthdayMember1}
         * @return a {@link CreateContactInputBirthdayMember1}
         */
        @jakarta.annotation.Nullable
        public CreateContactInputBirthdayMember1 getCreateContactInputBirthdayMember1() {
            return this.backingStore.get("createContactInputBirthdayMember1");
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
            if (this.getCreateContactInputBirthdayMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCreateContactInputBirthdayMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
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
                writer.writeObjectValue(null, this.getCreateContactInputBirthdayMember1());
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
         * Sets the CreateContactInput_birthdayMember1 property value. Composed type representation for type {@link CreateContactInputBirthdayMember1}
         * @param value Value to set for the CreateContactInput_birthdayMember1 property.
         */
        public void setCreateContactInputBirthdayMember1(@jakarta.annotation.Nullable final CreateContactInputBirthdayMember1 value) {
            this.backingStore.set("createContactInputBirthdayMember1", value);
        }
        /**
         * Sets the DateOnly property value. Composed type representation for type {@link LocalDate}
         * @param value Value to set for the DateOnly property.
         */
        public void setDateOnly(@jakarta.annotation.Nullable final LocalDate value) {
            this.backingStore.set("dateOnly", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link CreateContactInputFirstNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CreateContactInputFirstName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CreateContactInputFirstName} and sets the default values.
         */
        public CreateContactInputFirstName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CreateContactInputFirstName}
         */
        @jakarta.annotation.Nonnull
        public static CreateContactInputFirstName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CreateContactInputFirstName result = new CreateContactInputFirstName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCreateContactInputFirstNameMember1(new CreateContactInputFirstNameMember1());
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
         * Gets the CreateContactInput_firstNameMember1 property value. Composed type representation for type {@link CreateContactInputFirstNameMember1}
         * @return a {@link CreateContactInputFirstNameMember1}
         */
        @jakarta.annotation.Nullable
        public CreateContactInputFirstNameMember1 getCreateContactInputFirstNameMember1() {
            return this.backingStore.get("createContactInputFirstNameMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCreateContactInputFirstNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCreateContactInputFirstNameMember1());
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
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getCreateContactInputFirstNameMember1());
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
         * Sets the CreateContactInput_firstNameMember1 property value. Composed type representation for type {@link CreateContactInputFirstNameMember1}
         * @param value Value to set for the CreateContactInput_firstNameMember1 property.
         */
        public void setCreateContactInputFirstNameMember1(@jakarta.annotation.Nullable final CreateContactInputFirstNameMember1 value) {
            this.backingStore.set("createContactInputFirstNameMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link CreateContactInputLastNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CreateContactInputLastName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CreateContactInputLastName} and sets the default values.
         */
        public CreateContactInputLastName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CreateContactInputLastName}
         */
        @jakarta.annotation.Nonnull
        public static CreateContactInputLastName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CreateContactInputLastName result = new CreateContactInputLastName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCreateContactInputLastNameMember1(new CreateContactInputLastNameMember1());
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
         * Gets the CreateContactInput_lastNameMember1 property value. Composed type representation for type {@link CreateContactInputLastNameMember1}
         * @return a {@link CreateContactInputLastNameMember1}
         */
        @jakarta.annotation.Nullable
        public CreateContactInputLastNameMember1 getCreateContactInputLastNameMember1() {
            return this.backingStore.get("createContactInputLastNameMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCreateContactInputLastNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCreateContactInputLastNameMember1());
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
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getCreateContactInputLastNameMember1());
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
         * Sets the CreateContactInput_lastNameMember1 property value. Composed type representation for type {@link CreateContactInputLastNameMember1}
         * @param value Value to set for the CreateContactInput_lastNameMember1 property.
         */
        public void setCreateContactInputLastNameMember1(@jakarta.annotation.Nullable final CreateContactInputLastNameMember1 value) {
            this.backingStore.set("createContactInputLastNameMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link CreateContactInputPhoneMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CreateContactInputPhone implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CreateContactInputPhone} and sets the default values.
         */
        public CreateContactInputPhone() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CreateContactInputPhone}
         */
        @jakarta.annotation.Nonnull
        public static CreateContactInputPhone createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CreateContactInputPhone result = new CreateContactInputPhone();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCreateContactInputPhoneMember1(new CreateContactInputPhoneMember1());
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
         * Gets the CreateContactInput_phoneMember1 property value. Composed type representation for type {@link CreateContactInputPhoneMember1}
         * @return a {@link CreateContactInputPhoneMember1}
         */
        @jakarta.annotation.Nullable
        public CreateContactInputPhoneMember1 getCreateContactInputPhoneMember1() {
            return this.backingStore.get("createContactInputPhoneMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCreateContactInputPhoneMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCreateContactInputPhoneMember1());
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
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getCreateContactInputPhoneMember1());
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
         * Sets the CreateContactInput_phoneMember1 property value. Composed type representation for type {@link CreateContactInputPhoneMember1}
         * @param value Value to set for the CreateContactInput_phoneMember1 property.
         */
        public void setCreateContactInputPhoneMember1(@jakarta.annotation.Nullable final CreateContactInputPhoneMember1 value) {
            this.backingStore.set("createContactInputPhoneMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link CreateContactInputSubjectIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class CreateContactInputSubjectId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link CreateContactInputSubjectId} and sets the default values.
         */
        public CreateContactInputSubjectId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link CreateContactInputSubjectId}
         */
        @jakarta.annotation.Nonnull
        public static CreateContactInputSubjectId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final CreateContactInputSubjectId result = new CreateContactInputSubjectId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setCreateContactInputSubjectIdMember1(new CreateContactInputSubjectIdMember1());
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
         * Gets the CreateContactInput_subjectIdMember1 property value. Composed type representation for type {@link CreateContactInputSubjectIdMember1}
         * @return a {@link CreateContactInputSubjectIdMember1}
         */
        @jakarta.annotation.Nullable
        public CreateContactInputSubjectIdMember1 getCreateContactInputSubjectIdMember1() {
            return this.backingStore.get("createContactInputSubjectIdMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getCreateContactInputSubjectIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getCreateContactInputSubjectIdMember1());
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
         * Serializes information the current object
         * @param writer Serialization writer to use to serialize this model
         */
        public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
            Objects.requireNonNull(writer);
            if (this.getString() != null) {
                writer.writeStringValue(null, this.getString());
            } else {
                writer.writeObjectValue(null, this.getCreateContactInputSubjectIdMember1());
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
         * Sets the CreateContactInput_subjectIdMember1 property value. Composed type representation for type {@link CreateContactInputSubjectIdMember1}
         * @param value Value to set for the CreateContactInput_subjectIdMember1 property.
         */
        public void setCreateContactInputSubjectIdMember1(@jakarta.annotation.Nullable final CreateContactInputSubjectIdMember1 value) {
            this.backingStore.set("createContactInputSubjectIdMember1", value);
        }
        /**
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
    }
}
