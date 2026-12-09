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
 * One contact to upsert, matched by its alias keys (subject id, email, phone). An alias key fillsonly a contact that has none; every other attribute given replaces the contact&apos;s, and null clearsit.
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
     * Gets the customFields property value. Typed custom field values keyed by the field&apos;s machine key, merged into the contact&apos;s. A newkey&apos;s first value sets the field&apos;s type: a boolean, a number, a date (an ISO string:`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in theWorkspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not aJavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A valueof a field the workspace has whose type does not read it (`&quot;42&quot;` for a number field, anyobject, list or null) fails the item, naming the field
     * @return a {@link UpsertContactInputCustomFields}
     */
    @jakarta.annotation.Nullable
    public UpsertContactInputCustomFields getCustomFields() {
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
        deserializerMap.put("avatar", (n) -> { this.setAvatar(n.getStringValue()); });
        deserializerMap.put("birthday", (n) -> { this.setBirthday(n.getLocalDateValue()); });
        deserializerMap.put("city", (n) -> { this.setCity(n.getStringValue()); });
        deserializerMap.put("country", (n) -> { this.setCountry(n.getStringValue()); });
        deserializerMap.put("customFields", (n) -> { this.setCustomFields(n.getObjectValue(UpsertContactInputCustomFields::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getStringValue()); });
        deserializerMap.put("emailConsent", (n) -> { this.setEmailConsent(n.getObjectValue(ImportedConsentEvidence::createFromDiscriminatorValue)); });
        deserializerMap.put("engagementTracking", (n) -> { this.setEngagementTracking(n.getObjectValue(ContactEngagementTrackingInput::createFromDiscriminatorValue)); });
        deserializerMap.put("firstName", (n) -> { this.setFirstName(n.getStringValue()); });
        deserializerMap.put("lastName", (n) -> { this.setLastName(n.getStringValue()); });
        deserializerMap.put("locale", (n) -> { this.setLocale(n.getStringValue()); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getStringValue()); });
        deserializerMap.put("smsConsent", (n) -> { this.setSmsConsent(n.getObjectValue(ImportedConsentEvidence::createFromDiscriminatorValue)); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getStringValue()); });
        deserializerMap.put("tags", (n) -> { this.setTags(n.getCollectionOfPrimitiveValues(String.class)); });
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
     * Gets the locale property value. BCP 47 language tag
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
     * Gets the smsConsent property value. The evidence of the SMS consent the contact&apos;s phone gave outside sphericon: records an`imported` SMS confirmation for the phone, as `POST /confirmations` does. Without it a phonestays unreachable on SMS. An item with it and no phone fails
     * @return a {@link ImportedConsentEvidence}
     */
    @jakarta.annotation.Nullable
    public ImportedConsentEvidence getSmsConsent() {
        return this.backingStore.get("smsConsent");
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
     * Gets the tags property value. Names of Tags to add to the contact, each created on first use. A Tag the contact has stays asit is, and none is removed
     * @return a {@link java.util.List<String>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<String> getTags() {
        return this.backingStore.get("tags");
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
        writer.writeObjectValue("emailConsent", this.getEmailConsent());
        writer.writeObjectValue("engagementTracking", this.getEngagementTracking());
        writer.writeStringValue("firstName", this.getFirstName());
        writer.writeStringValue("lastName", this.getLastName());
        writer.writeStringValue("locale", this.getLocale());
        writer.writeStringValue("phone", this.getPhone());
        writer.writeObjectValue("smsConsent", this.getSmsConsent());
        writer.writeStringValue("subjectId", this.getSubjectId());
        writer.writeCollectionOfPrimitiveValues("tags", this.getTags());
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
     * Sets the customFields property value. Typed custom field values keyed by the field&apos;s machine key, merged into the contact&apos;s. A newkey&apos;s first value sets the field&apos;s type: a boolean, a number, a date (an ISO string:`2026-01-15T10:00:00Z`, `2026-01-15T10:00:00` or `2026-01-15`, the last two read in theWorkspace time zone) or text. Send a date without time as a `YYYY-MM-DD` string, not aJavaScript `Date`: that serializes as UTC and lands on the previous day east of UTC. A valueof a field the workspace has whose type does not read it (`&quot;42&quot;` for a number field, anyobject, list or null) fails the item, naming the field
     * @param value Value to set for the customFields property.
     */
    public void setCustomFields(@jakarta.annotation.Nullable final UpsertContactInputCustomFields value) {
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
     * Sets the locale property value. BCP 47 language tag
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
    public void setSubjectId(@jakarta.annotation.Nullable final String value) {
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
    public void setTimeZone(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("timeZone", value);
    }
}
