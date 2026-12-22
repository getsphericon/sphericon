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
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * The Enrollment identity carried by its beginning and every terminal outcome.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EnrollmentWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EnrollmentWebhookData} and sets the default values.
     */
    public EnrollmentWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EnrollmentWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static EnrollmentWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EnrollmentWebhookData();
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
     * Gets the automationId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAutomationId() {
        return this.backingStore.get("automationId");
    }
    /**
     * Gets the automationVersion property value. The Automation version on which the Enrollment began.
     * @return a {@link Integer}
     */
    @jakarta.annotation.Nullable
    public Integer getAutomationVersion() {
        return this.backingStore.get("automationVersion");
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
     * Gets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the email property value. The email property
     * @return a {@link EnrollmentWebhookDataEmail}
     */
    @jakarta.annotation.Nullable
    public EnrollmentWebhookDataEmail getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * Gets the enrollmentId property value. Matches the Enrollment across its beginning and terminal outcome.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getEnrollmentId() {
        return this.backingStore.get("enrollmentId");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(5);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getStringValue()); });
        deserializerMap.put("automationVersion", (n) -> { this.setAutomationVersion(n.getIntegerValue()); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(EnrollmentWebhookDataEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("enrollmentId", (n) -> { this.setEnrollmentId(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("automationId", this.getAutomationId());
        writer.writeIntegerValue("automationVersion", this.getAutomationVersion());
        writer.writeStringValue("contactId", this.getContactId());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeStringValue("enrollmentId", this.getEnrollmentId());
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
     * Sets the automationId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the automationId property.
     */
    public void setAutomationId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("automationId", value);
    }
    /**
     * Sets the automationVersion property value. The Automation version on which the Enrollment began.
     * @param value Value to set for the automationVersion property.
     */
    public void setAutomationVersion(@jakarta.annotation.Nullable final Integer value) {
        this.backingStore.set("automationVersion", value);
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
     * Sets the contactId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the email property value. The email property
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final EnrollmentWebhookDataEmail value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the enrollmentId property value. Matches the Enrollment across its beginning and terminal outcome.
     * @param value Value to set for the enrollmentId property.
     */
    public void setEnrollmentId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("enrollmentId", value);
    }
    /**
     * Composed type wrapper for classes {@link EnrollmentWebhookDataEmailMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EnrollmentWebhookDataEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EnrollmentWebhookDataEmail} and sets the default values.
         */
        public EnrollmentWebhookDataEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EnrollmentWebhookDataEmail}
         */
        @jakarta.annotation.Nonnull
        public static EnrollmentWebhookDataEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EnrollmentWebhookDataEmail result = new EnrollmentWebhookDataEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEnrollmentWebhookDataEmailMember1(new EnrollmentWebhookDataEmailMember1());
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
         * Gets the EnrollmentWebhookData_emailMember1 property value. Composed type representation for type {@link EnrollmentWebhookDataEmailMember1}
         * @return a {@link EnrollmentWebhookDataEmailMember1}
         */
        @jakarta.annotation.Nullable
        public EnrollmentWebhookDataEmailMember1 getEnrollmentWebhookDataEmailMember1() {
            return this.backingStore.get("enrollmentWebhookDataEmailMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEnrollmentWebhookDataEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEnrollmentWebhookDataEmailMember1());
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
                writer.writeObjectValue(null, this.getEnrollmentWebhookDataEmailMember1());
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
         * Sets the EnrollmentWebhookData_emailMember1 property value. Composed type representation for type {@link EnrollmentWebhookDataEmailMember1}
         * @param value Value to set for the EnrollmentWebhookData_emailMember1 property.
         */
        public void setEnrollmentWebhookDataEmailMember1(@jakarta.annotation.Nullable final EnrollmentWebhookDataEmailMember1 value) {
            this.backingStore.set("enrollmentWebhookDataEmailMember1", value);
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
