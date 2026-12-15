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
 * One contact to upsert, matched by its alias keys (subject id, email, phone). `subjectId` fillsonly a contact that has none. `email` and `phone` fill a contact that has none, and replace thoseof a contact found by its `subjectId`: a new address or phone another contact holds is left out,the rest of the item is written and the item carries the `keys_name_two_contacts` warning. A null`email` or `phone` clears nothing. Every other attribute given replaces the contact&apos;s, and nullclears it.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class UpsertContactInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link UpsertContactInput} and sets the default values.
     */
    public UpsertContactInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link UpsertContactInput}
     */
    @jakarta.annotation.Nonnull
    public static UpsertContactInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new UpsertContactInput();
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
     * @return a {@link UpsertContactInputBirthday}
     */
    @jakarta.annotation.Nullable
    public UpsertContactInputBirthday getBirthday() {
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
     * Gets the customFields property value. Typed custom field values keyed by the field&apos;s machine key, merged into the contact&apos;s. A newkey&apos;s first value sets the field&apos;s type: a boolean, a number, a date (an ISO string:`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in theWorkspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not aJavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A valueof a field the workspace has whose type does not read it (`&quot;42&quot;` for a number field, anyobject, list or null) fails the item, naming the field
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
     * Gets the emailConsent property value. The evidence of the email consent the contact&apos;s address gave outside sphericon: records an`imported` email confirmation for the address, as `POST /confirmations` does, which a workspacerequiring confirmed opt-in needs to mail it. It lifts no opt-out, and a confirmation alreadystanding that is stronger stays. An item with it and no email fails
     * @return a {@link ImportedConsentEvidence}
     */
    @jakarta.annotation.Nullable
    public ImportedConsentEvidence getEmailConsent() {
        return this.backingStore.get("emailConsent");
    }
    /**
     * Gets the engagementTracking property value. The Engagement tracking consent the contact&apos;s Destinations gave outside sphericon, recorded as`imported`, as `POST /engagement-tracking-consents` does. An item with consent for its emailand no email fails, and so does one with consent for its phone and no phone
     * @return a {@link ContactEngagementTrackingInput}
     */
    @jakarta.annotation.Nullable
    public ContactEngagementTrackingInput getEngagementTracking() {
        return this.backingStore.get("engagementTracking");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(16);
        deserializerMap.put("avatar", (n) -> { this.setAvatar(n.getObjectValue(ImageUrl::createFromDiscriminatorValue)); });
        deserializerMap.put("birthday", (n) -> { this.setBirthday(n.getObjectValue(UpsertContactInputBirthday::createFromDiscriminatorValue)); });
        deserializerMap.put("city", (n) -> { this.setCity(n.getObjectValue(ContactCity::createFromDiscriminatorValue)); });
        deserializerMap.put("country", (n) -> { this.setCountry(n.getObjectValue(CountryCode::createFromDiscriminatorValue)); });
        deserializerMap.put("customFields", (n) -> { this.setCustomFields(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(EmailAddress::createFromDiscriminatorValue)); });
        deserializerMap.put("emailConsent", (n) -> { this.setEmailConsent(n.getObjectValue(ImportedConsentEvidence::createFromDiscriminatorValue)); });
        deserializerMap.put("engagementTracking", (n) -> { this.setEngagementTracking(n.getObjectValue(ContactEngagementTrackingInput::createFromDiscriminatorValue)); });
        deserializerMap.put("firstName", (n) -> { this.setFirstName(n.getObjectValue(UpsertContactInputFirstName::createFromDiscriminatorValue)); });
        deserializerMap.put("lastName", (n) -> { this.setLastName(n.getObjectValue(UpsertContactInputLastName::createFromDiscriminatorValue)); });
        deserializerMap.put("locale", (n) -> { this.setLocale(n.getObjectValue(LocaleTag::createFromDiscriminatorValue)); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getObjectValue(UpsertContactInputPhone::createFromDiscriminatorValue)); });
        deserializerMap.put("smsConsent", (n) -> { this.setSmsConsent(n.getObjectValue(ImportedConsentEvidence::createFromDiscriminatorValue)); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getObjectValue(UpsertContactInputSubjectId::createFromDiscriminatorValue)); });
        deserializerMap.put("tags", (n) -> { this.setTags(n.getCollectionOfPrimitiveValues(String.class)); });
        deserializerMap.put("timeZone", (n) -> { this.setTimeZone(n.getObjectValue(TimeZoneName::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the firstName property value. First name
     * @return a {@link UpsertContactInputFirstName}
     */
    @jakarta.annotation.Nullable
    public UpsertContactInputFirstName getFirstName() {
        return this.backingStore.get("firstName");
    }
    /**
     * Gets the lastName property value. Last name
     * @return a {@link UpsertContactInputLastName}
     */
    @jakarta.annotation.Nullable
    public UpsertContactInputLastName getLastName() {
        return this.backingStore.get("lastName");
    }
    /**
     * Gets the locale property value. BCP 47 language tag
     * @return a {@link LocaleTag}
     */
    @jakarta.annotation.Nullable
    public LocaleTag getLocale() {
        return this.backingStore.get("locale");
    }
    /**
     * Gets the phone property value. Phone number  an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact&apos;s `country`; one that does not parse is refused on `phone`
     * @return a {@link UpsertContactInputPhone}
     */
    @jakarta.annotation.Nullable
    public UpsertContactInputPhone getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the smsConsent property value. The evidence of the SMS consent the contact&apos;s phone gave outside sphericon: records an`imported` SMS confirmation for the phone, as `POST /confirmations` does. Without it a phonestays unreachable on SMS. An item with it and no phone fails
     * @return a {@link ImportedConsentEvidence}
     */
    @jakarta.annotation.Nullable
    public ImportedConsentEvidence getSmsConsent() {
        return this.backingStore.get("smsConsent");
    }
    /**
     * Gets the subjectId property value. The customer&apos;s own user id  an alias key
     * @return a {@link UpsertContactInputSubjectId}
     */
    @jakarta.annotation.Nullable
    public UpsertContactInputSubjectId getSubjectId() {
        return this.backingStore.get("subjectId");
    }
    /**
     * Gets the tags property value. Names of Tags to add to the contact, each created on first use. A Tag the contact has stays asit is, and none is removed
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getTags() {
        return this.backingStore.get("tags");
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
        writer.writeObjectValue("emailConsent", this.getEmailConsent());
        writer.writeObjectValue("engagementTracking", this.getEngagementTracking());
        writer.writeObjectValue("firstName", this.getFirstName());
        writer.writeObjectValue("lastName", this.getLastName());
        writer.writeObjectValue("locale", this.getLocale());
        writer.writeObjectValue("phone", this.getPhone());
        writer.writeObjectValue("smsConsent", this.getSmsConsent());
        writer.writeObjectValue("subjectId", this.getSubjectId());
        writer.writeCollectionOfPrimitiveValues("tags", this.getTags());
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
    public void setBirthday(@jakarta.annotation.Nullable final UpsertContactInputBirthday value) {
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
     * Sets the customFields property value. Typed custom field values keyed by the field&apos;s machine key, merged into the contact&apos;s. A newkey&apos;s first value sets the field&apos;s type: a boolean, a number, a date (an ISO string:`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in theWorkspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not aJavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A valueof a field the workspace has whose type does not read it (`&quot;42&quot;` for a number field, anyobject, list or null) fails the item, naming the field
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
     * Sets the emailConsent property value. The evidence of the email consent the contact&apos;s address gave outside sphericon: records an`imported` email confirmation for the address, as `POST /confirmations` does, which a workspacerequiring confirmed opt-in needs to mail it. It lifts no opt-out, and a confirmation alreadystanding that is stronger stays. An item with it and no email fails
     * @param value Value to set for the emailConsent property.
     */
    public void setEmailConsent(@jakarta.annotation.Nullable final ImportedConsentEvidence value) {
        this.backingStore.set("emailConsent", value);
    }
    /**
     * Sets the engagementTracking property value. The Engagement tracking consent the contact&apos;s Destinations gave outside sphericon, recorded as`imported`, as `POST /engagement-tracking-consents` does. An item with consent for its emailand no email fails, and so does one with consent for its phone and no phone
     * @param value Value to set for the engagementTracking property.
     */
    public void setEngagementTracking(@jakarta.annotation.Nullable final ContactEngagementTrackingInput value) {
        this.backingStore.set("engagementTracking", value);
    }
    /**
     * Sets the firstName property value. First name
     * @param value Value to set for the firstName property.
     */
    public void setFirstName(@jakarta.annotation.Nullable final UpsertContactInputFirstName value) {
        this.backingStore.set("firstName", value);
    }
    /**
     * Sets the lastName property value. Last name
     * @param value Value to set for the lastName property.
     */
    public void setLastName(@jakarta.annotation.Nullable final UpsertContactInputLastName value) {
        this.backingStore.set("lastName", value);
    }
    /**
     * Sets the locale property value. BCP 47 language tag
     * @param value Value to set for the locale property.
     */
    public void setLocale(@jakarta.annotation.Nullable final LocaleTag value) {
        this.backingStore.set("locale", value);
    }
    /**
     * Sets the phone property value. Phone number  an alias key, stored in E.164 (`+14155550100`). A number without a country codeis read with the contact&apos;s `country`; one that does not parse is refused on `phone`
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final UpsertContactInputPhone value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the smsConsent property value. The evidence of the SMS consent the contact&apos;s phone gave outside sphericon: records an`imported` SMS confirmation for the phone, as `POST /confirmations` does. Without it a phonestays unreachable on SMS. An item with it and no phone fails
     * @param value Value to set for the smsConsent property.
     */
    public void setSmsConsent(@jakarta.annotation.Nullable final ImportedConsentEvidence value) {
        this.backingStore.set("smsConsent", value);
    }
    /**
     * Sets the subjectId property value. The customer&apos;s own user id  an alias key
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final UpsertContactInputSubjectId value) {
        this.backingStore.set("subjectId", value);
    }
    /**
     * Sets the tags property value. Names of Tags to add to the contact, each created on first use. A Tag the contact has stays asit is, and none is removed
     * @param value Value to set for the tags property.
     */
    public void setTags(@jakarta.annotation.Nullable final java.util.List<String> value) {
        this.backingStore.set("tags", value);
    }
    /**
     * Sets the timeZone property value. IANA time zone identifier
     * @param value Value to set for the timeZone property.
     */
    public void setTimeZone(@jakarta.annotation.Nullable final TimeZoneName value) {
        this.backingStore.set("timeZone", value);
    }
    /**
     * Composed type wrapper for classes {@link LocalDate}, {@link UpsertContactInputBirthdayMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class UpsertContactInputBirthday implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link UpsertContactInputBirthday} and sets the default values.
         */
        public UpsertContactInputBirthday() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link UpsertContactInputBirthday}
         */
        @jakarta.annotation.Nonnull
        public static UpsertContactInputBirthday createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final UpsertContactInputBirthday result = new UpsertContactInputBirthday();
            if (parseNode.getLocalDateValue() != null) {
                result.setDateOnly(parseNode.getLocalDateValue());
            } else {
                result.setUpsertContactInputBirthdayMember1(new UpsertContactInputBirthdayMember1());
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
            if (this.getUpsertContactInputBirthdayMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getUpsertContactInputBirthdayMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the UpsertContactInput_birthdayMember1 property value. Composed type representation for type {@link UpsertContactInputBirthdayMember1}
         * @return a {@link UpsertContactInputBirthdayMember1}
         */
        @jakarta.annotation.Nullable
        public UpsertContactInputBirthdayMember1 getUpsertContactInputBirthdayMember1() {
            return this.backingStore.get("upsertContactInputBirthdayMember1");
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
                writer.writeObjectValue(null, this.getUpsertContactInputBirthdayMember1());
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
         * Sets the UpsertContactInput_birthdayMember1 property value. Composed type representation for type {@link UpsertContactInputBirthdayMember1}
         * @param value Value to set for the UpsertContactInput_birthdayMember1 property.
         */
        public void setUpsertContactInputBirthdayMember1(@jakarta.annotation.Nullable final UpsertContactInputBirthdayMember1 value) {
            this.backingStore.set("upsertContactInputBirthdayMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link UpsertContactInputFirstNameMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class UpsertContactInputFirstName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link UpsertContactInputFirstName} and sets the default values.
         */
        public UpsertContactInputFirstName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link UpsertContactInputFirstName}
         */
        @jakarta.annotation.Nonnull
        public static UpsertContactInputFirstName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final UpsertContactInputFirstName result = new UpsertContactInputFirstName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setUpsertContactInputFirstNameMember1(new UpsertContactInputFirstNameMember1());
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
            if (this.getUpsertContactInputFirstNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getUpsertContactInputFirstNameMember1());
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
         * Gets the UpsertContactInput_firstNameMember1 property value. Composed type representation for type {@link UpsertContactInputFirstNameMember1}
         * @return a {@link UpsertContactInputFirstNameMember1}
         */
        @jakarta.annotation.Nullable
        public UpsertContactInputFirstNameMember1 getUpsertContactInputFirstNameMember1() {
            return this.backingStore.get("upsertContactInputFirstNameMember1");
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
                writer.writeObjectValue(null, this.getUpsertContactInputFirstNameMember1());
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
         * Sets the UpsertContactInput_firstNameMember1 property value. Composed type representation for type {@link UpsertContactInputFirstNameMember1}
         * @param value Value to set for the UpsertContactInput_firstNameMember1 property.
         */
        public void setUpsertContactInputFirstNameMember1(@jakarta.annotation.Nullable final UpsertContactInputFirstNameMember1 value) {
            this.backingStore.set("upsertContactInputFirstNameMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link UpsertContactInputLastNameMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class UpsertContactInputLastName implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link UpsertContactInputLastName} and sets the default values.
         */
        public UpsertContactInputLastName() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link UpsertContactInputLastName}
         */
        @jakarta.annotation.Nonnull
        public static UpsertContactInputLastName createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final UpsertContactInputLastName result = new UpsertContactInputLastName();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setUpsertContactInputLastNameMember1(new UpsertContactInputLastNameMember1());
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
            if (this.getUpsertContactInputLastNameMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getUpsertContactInputLastNameMember1());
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
         * Gets the UpsertContactInput_lastNameMember1 property value. Composed type representation for type {@link UpsertContactInputLastNameMember1}
         * @return a {@link UpsertContactInputLastNameMember1}
         */
        @jakarta.annotation.Nullable
        public UpsertContactInputLastNameMember1 getUpsertContactInputLastNameMember1() {
            return this.backingStore.get("upsertContactInputLastNameMember1");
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
                writer.writeObjectValue(null, this.getUpsertContactInputLastNameMember1());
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
         * Sets the UpsertContactInput_lastNameMember1 property value. Composed type representation for type {@link UpsertContactInputLastNameMember1}
         * @param value Value to set for the UpsertContactInput_lastNameMember1 property.
         */
        public void setUpsertContactInputLastNameMember1(@jakarta.annotation.Nullable final UpsertContactInputLastNameMember1 value) {
            this.backingStore.set("upsertContactInputLastNameMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link UpsertContactInputPhoneMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class UpsertContactInputPhone implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link UpsertContactInputPhone} and sets the default values.
         */
        public UpsertContactInputPhone() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link UpsertContactInputPhone}
         */
        @jakarta.annotation.Nonnull
        public static UpsertContactInputPhone createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final UpsertContactInputPhone result = new UpsertContactInputPhone();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setUpsertContactInputPhoneMember1(new UpsertContactInputPhoneMember1());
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
            if (this.getUpsertContactInputPhoneMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getUpsertContactInputPhoneMember1());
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
         * Gets the UpsertContactInput_phoneMember1 property value. Composed type representation for type {@link UpsertContactInputPhoneMember1}
         * @return a {@link UpsertContactInputPhoneMember1}
         */
        @jakarta.annotation.Nullable
        public UpsertContactInputPhoneMember1 getUpsertContactInputPhoneMember1() {
            return this.backingStore.get("upsertContactInputPhoneMember1");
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
                writer.writeObjectValue(null, this.getUpsertContactInputPhoneMember1());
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
         * Sets the UpsertContactInput_phoneMember1 property value. Composed type representation for type {@link UpsertContactInputPhoneMember1}
         * @param value Value to set for the UpsertContactInput_phoneMember1 property.
         */
        public void setUpsertContactInputPhoneMember1(@jakarta.annotation.Nullable final UpsertContactInputPhoneMember1 value) {
            this.backingStore.set("upsertContactInputPhoneMember1", value);
        }
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link UpsertContactInputSubjectIdMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class UpsertContactInputSubjectId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link UpsertContactInputSubjectId} and sets the default values.
         */
        public UpsertContactInputSubjectId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link UpsertContactInputSubjectId}
         */
        @jakarta.annotation.Nonnull
        public static UpsertContactInputSubjectId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final UpsertContactInputSubjectId result = new UpsertContactInputSubjectId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setUpsertContactInputSubjectIdMember1(new UpsertContactInputSubjectIdMember1());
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
            if (this.getUpsertContactInputSubjectIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getUpsertContactInputSubjectIdMember1());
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
         * Gets the UpsertContactInput_subjectIdMember1 property value. Composed type representation for type {@link UpsertContactInputSubjectIdMember1}
         * @return a {@link UpsertContactInputSubjectIdMember1}
         */
        @jakarta.annotation.Nullable
        public UpsertContactInputSubjectIdMember1 getUpsertContactInputSubjectIdMember1() {
            return this.backingStore.get("upsertContactInputSubjectIdMember1");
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
                writer.writeObjectValue(null, this.getUpsertContactInputSubjectIdMember1());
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
         * Sets the UpsertContactInput_subjectIdMember1 property value. Composed type representation for type {@link UpsertContactInputSubjectIdMember1}
         * @param value Value to set for the UpsertContactInput_subjectIdMember1 property.
         */
        public void setUpsertContactInputSubjectIdMember1(@jakarta.annotation.Nullable final UpsertContactInputSubjectIdMember1 value) {
            this.backingStore.set("upsertContactInputSubjectIdMember1", value);
        }
    }
}
