package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.AdditionalDataHolder;
import com.microsoft.kiota.serialization.ComposedTypeWrapper;
import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
import com.microsoft.kiota.serialization.ParseNodeHelper;
import com.microsoft.kiota.serialization.SerializationWriter;
import com.microsoft.kiota.store.BackedModel;
import com.microsoft.kiota.store.BackingStore;
import com.microsoft.kiota.store.BackingStoreFactorySingleton;
import java.time.LocalDate;
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * Contact resource
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ContactResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ContactResource} and sets the default values.
     */
    public ContactResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ContactResource}
     */
    @jakarta.annotation.Nonnull
    public static ContactResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ContactResource();
    }
    /**
     * Gets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @return a {@link Map<String, Object>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, Object> getAdditionalData() {
        Map<String, Object> value = this.backingStore.get("additionalData");
        if(value == null) {
            value = new HashMap<>();
            this.setAdditionalData(value);
        }
        return value;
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
     * @return a {@link ContactResourceBirthday}
     */
    @jakarta.annotation.Nullable
    public ContactResourceBirthday getBirthday() {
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
     * Gets the createdAt property value. Creation timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the customFields property value. Typed custom field values keyed by the field&apos;s machine key
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getCustomFields() {
        return this.backingStore.get("customFields");
    }
    /**
     * Gets the email property value. Email address  an alias key. May be null for anonymous contacts.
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(16);
        deserializerMap.put("avatar", (n) -> { this.setAvatar(n.getObjectValue(ImageUrl::createFromDiscriminatorValue)); });
        deserializerMap.put("birthday", (n) -> { this.setBirthday(n.getObjectValue(ContactResourceBirthday::createFromDiscriminatorValue)); });
        deserializerMap.put("city", (n) -> { this.setCity(n.getObjectValue(ContactCity::createFromDiscriminatorValue)); });
        deserializerMap.put("country", (n) -> { this.setCountry(n.getObjectValue(CountryCode::createFromDiscriminatorValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("customFields", (n) -> { this.setCustomFields(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(EmailAddress::createFromDiscriminatorValue)); });
        deserializerMap.put("firstName", (n) -> { this.setFirstName(n.getObjectValue(ContactResourceFirstName::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("lastName", (n) -> { this.setLastName(n.getObjectValue(ContactResourceLastName::createFromDiscriminatorValue)); });
        deserializerMap.put("locale", (n) -> { this.setLocale(n.getObjectValue(LocaleTag::createFromDiscriminatorValue)); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getObjectValue(ContactResourcePhone::createFromDiscriminatorValue)); });
        deserializerMap.put("revision", (n) -> { this.setRevision(n.getIntegerValue()); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getObjectValue(ContactResourceSubjectId::createFromDiscriminatorValue)); });
        deserializerMap.put("timeZone", (n) -> { this.setTimeZone(n.getObjectValue(TimeZoneName::createFromDiscriminatorValue)); });
        deserializerMap.put("updatedAt", (n) -> { this.setUpdatedAt(n.getOffsetDateTimeValue()); });
        return deserializerMap;
    }
    /**
     * Gets the firstName property value. First name
     * @return a {@link ContactResourceFirstName}
     */
    @jakarta.annotation.Nullable
    public ContactResourceFirstName getFirstName() {
        return this.backingStore.get("firstName");
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the lastName property value. Last name
     * @return a {@link ContactResourceLastName}
     */
    @jakarta.annotation.Nullable
    public ContactResourceLastName getLastName() {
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
     * Gets the phone property value. Phone number in E.164 (`+14155550100`)  an alias key. May be null.
     * @return a {@link ContactResourcePhone}
     */
    @jakarta.annotation.Nullable
    public ContactResourcePhone getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`. Every write of the contact moves it: an update, an Identify or import that changes it, a tag applied or removed
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getRevision() {
        return this.backingStore.get("revision");
    }
    /**
     * Gets the subjectId property value. The customer&apos;s own user id  an alias key. May be null.
     * @return a {@link ContactResourceSubjectId}
     */
    @jakarta.annotation.Nullable
    public ContactResourceSubjectId getSubjectId() {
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
     * Gets the updatedAt property value. Last update timestamp
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getUpdatedAt() {
        return this.backingStore.get("updatedAt");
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
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("customFields", this.getCustomFields());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeObjectValue("firstName", this.getFirstName());
        writer.writeStringValue("id", this.getId());
        writer.writeObjectValue("lastName", this.getLastName());
        writer.writeObjectValue("locale", this.getLocale());
        writer.writeObjectValue("phone", this.getPhone());
        writer.writeIntegerValue("revision", this.getRevision());
        writer.writeObjectValue("subjectId", this.getSubjectId());
        writer.writeObjectValue("timeZone", this.getTimeZone());
        writer.writeOffsetDateTimeValue("updatedAt", this.getUpdatedAt());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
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
    public void setBirthday(@jakarta.annotation.Nullable final ContactResourceBirthday value) {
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
     * Sets the createdAt property value. Creation timestamp
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the customFields property value. Typed custom field values keyed by the field&apos;s machine key
     * @param value Value to set for the customFields property.
     */
    public void setCustomFields(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("customFields", value);
    }
    /**
     * Sets the email property value. Email address  an alias key. May be null for anonymous contacts.
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final EmailAddress value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the firstName property value. First name
     * @param value Value to set for the firstName property.
     */
    public void setFirstName(@jakarta.annotation.Nullable final ContactResourceFirstName value) {
        this.backingStore.set("firstName", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the lastName property value. Last name
     * @param value Value to set for the lastName property.
     */
    public void setLastName(@jakarta.annotation.Nullable final ContactResourceLastName value) {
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
     * Sets the phone property value. Phone number in E.164 (`+14155550100`)  an alias key. May be null.
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final ContactResourcePhone value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the revision property value. The revision of the state this answer shows (ADR 0119, 0222), which is also the answer&apos;s `ETag`: an update names it in `If-Match`. Every write of the contact moves it: an update, an Identify or import that changes it, a tag applied or removed
     * @param value Value to set for the revision property.
     */
    public void setRevision(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("revision", value);
    }
    /**
     * Sets the subjectId property value. The customer&apos;s own user id  an alias key. May be null.
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final ContactResourceSubjectId value) {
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
     * Sets the updatedAt property value. Last update timestamp
     * @param value Value to set for the updatedAt property.
     */
    public void setUpdatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("updatedAt", value);
    }
    /**
     * Composed type wrapper for classes {@link ContactResourceBirthdayMember1}, {@link LocalDate}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactResourceBirthday implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactResourceBirthday} and sets the default values.
         */
        public ContactResourceBirthday() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactResourceBirthday}
         */
        @jakarta.annotation.Nonnull
        public static ContactResourceBirthday createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactResourceBirthday result = new ContactResourceBirthday();
            if (parseNode.getLocalDateValue() != null) {
                result.setDateOnly(parseNode.getLocalDateValue());
            } else {
                result.setContactResourceBirthdayMember1(new ContactResourceBirthdayMember1());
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
         * Gets the ContactResource_birthdayMember1 property value. Composed type representation for type {@link ContactResourceBirthdayMember1}
         * @return a {@link ContactResourceBirthdayMember1}
         */
        @jakarta.annotation.Nullable
        public ContactResourceBirthdayMember1 getContactResourceBirthdayMember1() {
            return this.backingStore.get("contactResourceBirthdayMember1");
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
            if (this.getContactResourceBirthdayMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactResourceBirthdayMember1());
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
                writer.writeObjectValue(null, this.getContactResourceBirthdayMember1());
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
         * Sets the ContactResource_birthdayMember1 property value. Composed type representation for type {@link ContactResourceBirthdayMember1}
         * @param value Value to set for the ContactResource_birthdayMember1 property.
         */
        public void setContactResourceBirthdayMember1(@jakarta.annotation.Nullable final ContactResourceBirthdayMember1 value) {
            this.backingStore.set("contactResourceBirthdayMember1", value);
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
     * Composed type wrapper for classes {@link ContactResourceFirstNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactResourceFirstName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactResourceFirstName} and sets the default values.
         */
        public ContactResourceFirstName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactResourceFirstName}
         */
        @jakarta.annotation.Nonnull
        public static ContactResourceFirstName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactResourceFirstName result = new ContactResourceFirstName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactResourceFirstNameMember1(new ContactResourceFirstNameMember1());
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
         * Gets the ContactResource_firstNameMember1 property value. Composed type representation for type {@link ContactResourceFirstNameMember1}
         * @return a {@link ContactResourceFirstNameMember1}
         */
        @jakarta.annotation.Nullable
        public ContactResourceFirstNameMember1 getContactResourceFirstNameMember1() {
            return this.backingStore.get("contactResourceFirstNameMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactResourceFirstNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactResourceFirstNameMember1());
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
                writer.writeObjectValue(null, this.getContactResourceFirstNameMember1());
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
         * Sets the ContactResource_firstNameMember1 property value. Composed type representation for type {@link ContactResourceFirstNameMember1}
         * @param value Value to set for the ContactResource_firstNameMember1 property.
         */
        public void setContactResourceFirstNameMember1(@jakarta.annotation.Nullable final ContactResourceFirstNameMember1 value) {
            this.backingStore.set("contactResourceFirstNameMember1", value);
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
     * Composed type wrapper for classes {@link ContactResourceLastNameMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactResourceLastName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactResourceLastName} and sets the default values.
         */
        public ContactResourceLastName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactResourceLastName}
         */
        @jakarta.annotation.Nonnull
        public static ContactResourceLastName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactResourceLastName result = new ContactResourceLastName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactResourceLastNameMember1(new ContactResourceLastNameMember1());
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
         * Gets the ContactResource_lastNameMember1 property value. Composed type representation for type {@link ContactResourceLastNameMember1}
         * @return a {@link ContactResourceLastNameMember1}
         */
        @jakarta.annotation.Nullable
        public ContactResourceLastNameMember1 getContactResourceLastNameMember1() {
            return this.backingStore.get("contactResourceLastNameMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactResourceLastNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactResourceLastNameMember1());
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
                writer.writeObjectValue(null, this.getContactResourceLastNameMember1());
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
         * Sets the ContactResource_lastNameMember1 property value. Composed type representation for type {@link ContactResourceLastNameMember1}
         * @param value Value to set for the ContactResource_lastNameMember1 property.
         */
        public void setContactResourceLastNameMember1(@jakarta.annotation.Nullable final ContactResourceLastNameMember1 value) {
            this.backingStore.set("contactResourceLastNameMember1", value);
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
     * Composed type wrapper for classes {@link ContactResourcePhoneMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactResourcePhone implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactResourcePhone} and sets the default values.
         */
        public ContactResourcePhone() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactResourcePhone}
         */
        @jakarta.annotation.Nonnull
        public static ContactResourcePhone createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactResourcePhone result = new ContactResourcePhone();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactResourcePhoneMember1(new ContactResourcePhoneMember1());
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
         * Gets the ContactResource_phoneMember1 property value. Composed type representation for type {@link ContactResourcePhoneMember1}
         * @return a {@link ContactResourcePhoneMember1}
         */
        @jakarta.annotation.Nullable
        public ContactResourcePhoneMember1 getContactResourcePhoneMember1() {
            return this.backingStore.get("contactResourcePhoneMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactResourcePhoneMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactResourcePhoneMember1());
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
                writer.writeObjectValue(null, this.getContactResourcePhoneMember1());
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
         * Sets the ContactResource_phoneMember1 property value. Composed type representation for type {@link ContactResourcePhoneMember1}
         * @param value Value to set for the ContactResource_phoneMember1 property.
         */
        public void setContactResourcePhoneMember1(@jakarta.annotation.Nullable final ContactResourcePhoneMember1 value) {
            this.backingStore.set("contactResourcePhoneMember1", value);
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
     * Composed type wrapper for classes {@link ContactResourceSubjectIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ContactResourceSubjectId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ContactResourceSubjectId} and sets the default values.
         */
        public ContactResourceSubjectId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ContactResourceSubjectId}
         */
        @jakarta.annotation.Nonnull
        public static ContactResourceSubjectId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ContactResourceSubjectId result = new ContactResourceSubjectId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setContactResourceSubjectIdMember1(new ContactResourceSubjectIdMember1());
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
         * Gets the ContactResource_subjectIdMember1 property value. Composed type representation for type {@link ContactResourceSubjectIdMember1}
         * @return a {@link ContactResourceSubjectIdMember1}
         */
        @jakarta.annotation.Nullable
        public ContactResourceSubjectIdMember1 getContactResourceSubjectIdMember1() {
            return this.backingStore.get("contactResourceSubjectIdMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getContactResourceSubjectIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getContactResourceSubjectIdMember1());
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
                writer.writeObjectValue(null, this.getContactResourceSubjectIdMember1());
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
         * Sets the ContactResource_subjectIdMember1 property value. Composed type representation for type {@link ContactResourceSubjectIdMember1}
         * @param value Value to set for the ContactResource_subjectIdMember1 property.
         */
        public void setContactResourceSubjectIdMember1(@jakarta.annotation.Nullable final ContactResourceSubjectIdMember1 value) {
            this.backingStore.set("contactResourceSubjectIdMember1", value);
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
