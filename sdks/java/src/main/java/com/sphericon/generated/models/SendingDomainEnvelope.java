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
 * The envelope one email Integration of the Workspace sends the Sending domain&apos;s mail with(ADR 0184), read with the domain&apos;s checks. Set a custom MAIL FROM at the Provider.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class SendingDomainEnvelope implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link SendingDomainEnvelope} and sets the default values.
     */
    public SendingDomainEnvelope() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link SendingDomainEnvelope}
     */
    @jakarta.annotation.Nonnull
    public static SendingDomainEnvelope createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new SendingDomainEnvelope();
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
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the checkedAt property value. When the envelope was last read; null for an externally managed envelope and before the first read
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getCheckedAt() {
        return this.backingStore.get("checkedAt");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(8);
        deserializerMap.put("checkedAt", (n) -> { this.setCheckedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getStringValue()); });
        deserializerMap.put("integrationName", (n) -> { this.setIntegrationName(n.getStringValue()); });
        deserializerMap.put("mailFrom", (n) -> { this.setMailFrom(n.getObjectValue(SendingDomainMailFrom::createFromDiscriminatorValue)); });
        deserializerMap.put("permissionNeeded", (n) -> { this.setPermissionNeeded(n.getObjectValue(SendingDomainEnvelopePermissionNeeded::createFromDiscriminatorValue)); });
        deserializerMap.put("provider", (n) -> { this.setProvider(n.getStringValue()); });
        deserializerMap.put("records", (n) -> { this.setRecords(n.getCollectionOfObjectValues(MailFromRecord::createFromDiscriminatorValue)); });
        deserializerMap.put("state", (n) -> { this.setState(n.getEnumValue(SendingDomainEnvelopeState::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the integrationId property value. The email Integration
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getIntegrationId() {
        return this.backingStore.get("integrationId");
    }
    /**
     * Gets the integrationName property value. The Integration&apos;s name
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getIntegrationName() {
        return this.backingStore.get("integrationName");
    }
    /**
     * Gets the mailFrom property value. The custom MAIL FROM; null unless `state` is `custom`
     * @return a {@link SendingDomainMailFrom}
     */
    @jakarta.annotation.Nullable
    public SendingDomainMailFrom getMailFrom() {
        return this.backingStore.get("mailFrom");
    }
    /**
     * Gets the permissionNeeded property value. The permission the Integration&apos;s credentials need to read the Provider&apos;s configuration; null unless `state` is `unknown`
     * @return a {@link SendingDomainEnvelopePermissionNeeded}
     */
    @jakarta.annotation.Nullable
    public SendingDomainEnvelopePermissionNeeded getPermissionNeeded() {
        return this.backingStore.get("permissionNeeded");
    }
    /**
     * Gets the provider property value. The id of its account&apos;s Provider
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getProvider() {
        return this.backingStore.get("provider");
    }
    /**
     * Gets the records property value. Records for the custom or recommended MAIL FROM subdomain, MX first; empty before a check, when the envelope is unknown or managed externally, or when the Provider recommends none
     * @return a {@link java.util.List<MailFromRecord>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<MailFromRecord> getRecords() {
        return this.backingStore.get("records");
    }
    /**
     * Gets the state property value. Where the envelope is set
     * @return a {@link SendingDomainEnvelopeState}
     */
    @jakarta.annotation.Nullable
    public SendingDomainEnvelopeState getState() {
        return this.backingStore.get("state");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("checkedAt", this.getCheckedAt());
        writer.writeStringValue("integrationId", this.getIntegrationId());
        writer.writeStringValue("integrationName", this.getIntegrationName());
        writer.writeObjectValue("mailFrom", this.getMailFrom());
        writer.writeObjectValue("permissionNeeded", this.getPermissionNeeded());
        writer.writeStringValue("provider", this.getProvider());
        writer.writeCollectionOfObjectValues("records", this.getRecords());
        writer.writeEnumValue("state", this.getState());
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
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the checkedAt property value. When the envelope was last read; null for an externally managed envelope and before the first read
     * @param value Value to set for the checkedAt property.
     */
    public void setCheckedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("checkedAt", value);
    }
    /**
     * Sets the integrationId property value. The email Integration
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the integrationName property value. The Integration&apos;s name
     * @param value Value to set for the integrationName property.
     */
    public void setIntegrationName(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("integrationName", value);
    }
    /**
     * Sets the mailFrom property value. The custom MAIL FROM; null unless `state` is `custom`
     * @param value Value to set for the mailFrom property.
     */
    public void setMailFrom(@jakarta.annotation.Nullable final SendingDomainMailFrom value) {
        this.backingStore.set("mailFrom", value);
    }
    /**
     * Sets the permissionNeeded property value. The permission the Integration&apos;s credentials need to read the Provider&apos;s configuration; null unless `state` is `unknown`
     * @param value Value to set for the permissionNeeded property.
     */
    public void setPermissionNeeded(@jakarta.annotation.Nullable final SendingDomainEnvelopePermissionNeeded value) {
        this.backingStore.set("permissionNeeded", value);
    }
    /**
     * Sets the provider property value. The id of its account&apos;s Provider
     * @param value Value to set for the provider property.
     */
    public void setProvider(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("provider", value);
    }
    /**
     * Sets the records property value. Records for the custom or recommended MAIL FROM subdomain, MX first; empty before a check, when the envelope is unknown or managed externally, or when the Provider recommends none
     * @param value Value to set for the records property.
     */
    public void setRecords(@jakarta.annotation.Nullable final java.util.List<MailFromRecord> value) {
        this.backingStore.set("records", value);
    }
    /**
     * Sets the state property value. Where the envelope is set
     * @param value Value to set for the state property.
     */
    public void setState(@jakarta.annotation.Nullable final SendingDomainEnvelopeState value) {
        this.backingStore.set("state", value);
    }
    /**
     * Composed type wrapper for classes {@link SendingDomainEnvelopePermissionNeededMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class SendingDomainEnvelopePermissionNeeded implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link SendingDomainEnvelopePermissionNeeded} and sets the default values.
         */
        public SendingDomainEnvelopePermissionNeeded() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link SendingDomainEnvelopePermissionNeeded}
         */
        @jakarta.annotation.Nonnull
        public static SendingDomainEnvelopePermissionNeeded createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final SendingDomainEnvelopePermissionNeeded result = new SendingDomainEnvelopePermissionNeeded();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setSendingDomainEnvelopePermissionNeededMember1(new SendingDomainEnvelopePermissionNeededMember1());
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
            if (this.getSendingDomainEnvelopePermissionNeededMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getSendingDomainEnvelopePermissionNeededMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the SendingDomainEnvelope_permissionNeededMember1 property value. Composed type representation for type {@link SendingDomainEnvelopePermissionNeededMember1}
         * @return a {@link SendingDomainEnvelopePermissionNeededMember1}
         */
        @jakarta.annotation.Nullable
        public SendingDomainEnvelopePermissionNeededMember1 getSendingDomainEnvelopePermissionNeededMember1() {
            return this.backingStore.get("sendingDomainEnvelopePermissionNeededMember1");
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
                writer.writeObjectValue(null, this.getSendingDomainEnvelopePermissionNeededMember1());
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
         * Sets the SendingDomainEnvelope_permissionNeededMember1 property value. Composed type representation for type {@link SendingDomainEnvelopePermissionNeededMember1}
         * @param value Value to set for the SendingDomainEnvelope_permissionNeededMember1 property.
         */
        public void setSendingDomainEnvelopePermissionNeededMember1(@jakarta.annotation.Nullable final SendingDomainEnvelopePermissionNeededMember1 value) {
            this.backingStore.set("sendingDomainEnvelopePermissionNeededMember1", value);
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
