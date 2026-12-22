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
import java.time.OffsetDateTime;
import java.util.HashMap;
import java.util.Map;
import java.util.Objects;
/**
 * The data of `contact.consent_superseded`
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class ConsentSupersededWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link ConsentSupersededWebhookData} and sets the default values.
     */
    public ConsentSupersededWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link ConsentSupersededWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static ConsentSupersededWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new ConsentSupersededWebhookData();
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
     * Gets the channel property value. A Channel whose messages track opens and clicks, so a Destination on it can consent to being tracked (ADR 0120)
     * @return a {@link EngagementTrackingChannel}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingChannel getChannel() {
        return this.backingStore.get("channel");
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
     * @return a {@link ConsentSupersededWebhookDataEmail}
     */
    @jakarta.annotation.Nullable
    public ConsentSupersededWebhookDataEmail getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(9);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(EngagementTrackingChannel::forValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(ConsentSupersededWebhookDataEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("observation", (n) -> { this.setObservation(n.getEnumValue(ConsentObservation::forValue)); });
        deserializerMap.put("observedAt", (n) -> { this.setObservedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getObjectValue(ConsentSupersededWebhookDataPhone::createFromDiscriminatorValue)); });
        deserializerMap.put("provenance", (n) -> { this.setProvenance(n.getObjectValue(ConsentSupersededWebhookDataProvenance::createFromDiscriminatorValue)); });
        deserializerMap.put("via", (n) -> { this.setVia(n.getObjectValue(ConsentSupersededWebhookDataVia::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the integrationId property value. The integrationId property
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getIntegrationId() {
        return this.backingStore.get("integrationId");
    }
    /**
     * Gets the observation property value. What a superseded consent observation saw
     * @return a {@link ConsentObservation}
     */
    @jakarta.annotation.Nullable
    public ConsentObservation getObservation() {
        return this.backingStore.get("observation");
    }
    /**
     * Gets the observedAt property value. The observedAt property
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getObservedAt() {
        return this.backingStore.get("observedAt");
    }
    /**
     * Gets the phone property value. The phone property
     * @return a {@link ConsentSupersededWebhookDataPhone}
     */
    @jakarta.annotation.Nullable
    public ConsentSupersededWebhookDataPhone getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the provenance property value. Who recorded it, on a tracking observation
     * @return a {@link ConsentSupersededWebhookDataProvenance}
     */
    @jakarta.annotation.Nullable
    public ConsentSupersededWebhookDataProvenance getProvenance() {
        return this.backingStore.get("provenance");
    }
    /**
     * Gets the via property value. How the person stopped, on a stop
     * @return a {@link ConsentSupersededWebhookDataVia}
     */
    @jakarta.annotation.Nullable
    public ConsentSupersededWebhookDataVia getVia() {
        return this.backingStore.get("via");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeStringValue("contactId", this.getContactId());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeObjectValue("integrationId", this.getIntegrationId());
        writer.writeEnumValue("observation", this.getObservation());
        writer.writeOffsetDateTimeValue("observedAt", this.getObservedAt());
        writer.writeObjectValue("phone", this.getPhone());
        writer.writeObjectValue("provenance", this.getProvenance());
        writer.writeObjectValue("via", this.getVia());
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
     * Sets the channel property value. A Channel whose messages track opens and clicks, so a Destination on it can consent to being tracked (ADR 0120)
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final EngagementTrackingChannel value) {
        this.backingStore.set("channel", value);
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
    public void setEmail(@jakarta.annotation.Nullable final ConsentSupersededWebhookDataEmail value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the integrationId property value. The integrationId property
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the observation property value. What a superseded consent observation saw
     * @param value Value to set for the observation property.
     */
    public void setObservation(@jakarta.annotation.Nullable final ConsentObservation value) {
        this.backingStore.set("observation", value);
    }
    /**
     * Sets the observedAt property value. The observedAt property
     * @param value Value to set for the observedAt property.
     */
    public void setObservedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("observedAt", value);
    }
    /**
     * Sets the phone property value. The phone property
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final ConsentSupersededWebhookDataPhone value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the provenance property value. Who recorded it, on a tracking observation
     * @param value Value to set for the provenance property.
     */
    public void setProvenance(@jakarta.annotation.Nullable final ConsentSupersededWebhookDataProvenance value) {
        this.backingStore.set("provenance", value);
    }
    /**
     * Sets the via property value. How the person stopped, on a stop
     * @param value Value to set for the via property.
     */
    public void setVia(@jakarta.annotation.Nullable final ConsentSupersededWebhookDataVia value) {
        this.backingStore.set("via", value);
    }
    /**
     * Composed type wrapper for classes {@link ConsentSupersededWebhookDataEmailMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConsentSupersededWebhookDataEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConsentSupersededWebhookDataEmail} and sets the default values.
         */
        public ConsentSupersededWebhookDataEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConsentSupersededWebhookDataEmail}
         */
        @jakarta.annotation.Nonnull
        public static ConsentSupersededWebhookDataEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConsentSupersededWebhookDataEmail result = new ConsentSupersededWebhookDataEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setConsentSupersededWebhookDataEmailMember1(new ConsentSupersededWebhookDataEmailMember1());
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
         * Gets the ConsentSupersededWebhookData_emailMember1 property value. Composed type representation for type {@link ConsentSupersededWebhookDataEmailMember1}
         * @return a {@link ConsentSupersededWebhookDataEmailMember1}
         */
        @jakarta.annotation.Nullable
        public ConsentSupersededWebhookDataEmailMember1 getConsentSupersededWebhookDataEmailMember1() {
            return this.backingStore.get("consentSupersededWebhookDataEmailMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConsentSupersededWebhookDataEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConsentSupersededWebhookDataEmailMember1());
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
                writer.writeObjectValue(null, this.getConsentSupersededWebhookDataEmailMember1());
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
         * Sets the ConsentSupersededWebhookData_emailMember1 property value. Composed type representation for type {@link ConsentSupersededWebhookDataEmailMember1}
         * @param value Value to set for the ConsentSupersededWebhookData_emailMember1 property.
         */
        public void setConsentSupersededWebhookDataEmailMember1(@jakarta.annotation.Nullable final ConsentSupersededWebhookDataEmailMember1 value) {
            this.backingStore.set("consentSupersededWebhookDataEmailMember1", value);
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
     * Composed type wrapper for classes {@link ConsentSupersededWebhookDataPhoneMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConsentSupersededWebhookDataPhone implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConsentSupersededWebhookDataPhone} and sets the default values.
         */
        public ConsentSupersededWebhookDataPhone() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConsentSupersededWebhookDataPhone}
         */
        @jakarta.annotation.Nonnull
        public static ConsentSupersededWebhookDataPhone createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConsentSupersededWebhookDataPhone result = new ConsentSupersededWebhookDataPhone();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setConsentSupersededWebhookDataPhoneMember1(new ConsentSupersededWebhookDataPhoneMember1());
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
         * Gets the ConsentSupersededWebhookData_phoneMember1 property value. Composed type representation for type {@link ConsentSupersededWebhookDataPhoneMember1}
         * @return a {@link ConsentSupersededWebhookDataPhoneMember1}
         */
        @jakarta.annotation.Nullable
        public ConsentSupersededWebhookDataPhoneMember1 getConsentSupersededWebhookDataPhoneMember1() {
            return this.backingStore.get("consentSupersededWebhookDataPhoneMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConsentSupersededWebhookDataPhoneMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConsentSupersededWebhookDataPhoneMember1());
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
                writer.writeObjectValue(null, this.getConsentSupersededWebhookDataPhoneMember1());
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
         * Sets the ConsentSupersededWebhookData_phoneMember1 property value. Composed type representation for type {@link ConsentSupersededWebhookDataPhoneMember1}
         * @param value Value to set for the ConsentSupersededWebhookData_phoneMember1 property.
         */
        public void setConsentSupersededWebhookDataPhoneMember1(@jakarta.annotation.Nullable final ConsentSupersededWebhookDataPhoneMember1 value) {
            this.backingStore.set("consentSupersededWebhookDataPhoneMember1", value);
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
     * Composed type wrapper for classes {@link ConsentSupersededWebhookDataProvenanceMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConsentSupersededWebhookDataProvenance implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConsentSupersededWebhookDataProvenance} and sets the default values.
         */
        public ConsentSupersededWebhookDataProvenance() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConsentSupersededWebhookDataProvenance}
         */
        @jakarta.annotation.Nonnull
        public static ConsentSupersededWebhookDataProvenance createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConsentSupersededWebhookDataProvenance result = new ConsentSupersededWebhookDataProvenance();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setConsentSupersededWebhookDataProvenanceMember1(new ConsentSupersededWebhookDataProvenanceMember1());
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
         * Gets the ConsentSupersededWebhookData_provenanceMember1 property value. Composed type representation for type {@link ConsentSupersededWebhookDataProvenanceMember1}
         * @return a {@link ConsentSupersededWebhookDataProvenanceMember1}
         */
        @jakarta.annotation.Nullable
        public ConsentSupersededWebhookDataProvenanceMember1 getConsentSupersededWebhookDataProvenanceMember1() {
            return this.backingStore.get("consentSupersededWebhookDataProvenanceMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConsentSupersededWebhookDataProvenanceMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConsentSupersededWebhookDataProvenanceMember1());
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
                writer.writeObjectValue(null, this.getConsentSupersededWebhookDataProvenanceMember1());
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
         * Sets the ConsentSupersededWebhookData_provenanceMember1 property value. Composed type representation for type {@link ConsentSupersededWebhookDataProvenanceMember1}
         * @param value Value to set for the ConsentSupersededWebhookData_provenanceMember1 property.
         */
        public void setConsentSupersededWebhookDataProvenanceMember1(@jakarta.annotation.Nullable final ConsentSupersededWebhookDataProvenanceMember1 value) {
            this.backingStore.set("consentSupersededWebhookDataProvenanceMember1", value);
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
     * Composed type wrapper for classes {@link ConsentSupersededWebhookDataViaMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class ConsentSupersededWebhookDataVia implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link ConsentSupersededWebhookDataVia} and sets the default values.
         */
        public ConsentSupersededWebhookDataVia() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link ConsentSupersededWebhookDataVia}
         */
        @jakarta.annotation.Nonnull
        public static ConsentSupersededWebhookDataVia createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final ConsentSupersededWebhookDataVia result = new ConsentSupersededWebhookDataVia();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setConsentSupersededWebhookDataViaMember1(new ConsentSupersededWebhookDataViaMember1());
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
         * Gets the ConsentSupersededWebhookData_viaMember1 property value. Composed type representation for type {@link ConsentSupersededWebhookDataViaMember1}
         * @return a {@link ConsentSupersededWebhookDataViaMember1}
         */
        @jakarta.annotation.Nullable
        public ConsentSupersededWebhookDataViaMember1 getConsentSupersededWebhookDataViaMember1() {
            return this.backingStore.get("consentSupersededWebhookDataViaMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getConsentSupersededWebhookDataViaMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getConsentSupersededWebhookDataViaMember1());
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
                writer.writeObjectValue(null, this.getConsentSupersededWebhookDataViaMember1());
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
         * Sets the ConsentSupersededWebhookData_viaMember1 property value. Composed type representation for type {@link ConsentSupersededWebhookDataViaMember1}
         * @param value Value to set for the ConsentSupersededWebhookData_viaMember1 property.
         */
        public void setConsentSupersededWebhookDataViaMember1(@jakarta.annotation.Nullable final ConsentSupersededWebhookDataViaMember1 value) {
            this.backingStore.set("consentSupersededWebhookDataViaMember1", value);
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
