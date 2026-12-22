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
 * The data of `contact.opt_outs_carried`
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class OptOutsCarriedWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link OptOutsCarriedWebhookData} and sets the default values.
     */
    public OptOutsCarriedWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link OptOutsCarriedWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static OptOutsCarriedWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new OptOutsCarriedWebhookData();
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
     * Gets the email property value. The Contact&apos;s new address, on email
     * @return a {@link OptOutsCarriedWebhookDataEmail}
     */
    @jakarta.annotation.Nullable
    public OptOutsCarriedWebhookDataEmail getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(EngagementTrackingChannel::forValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getStringValue()); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(OptOutsCarriedWebhookDataEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("observedAt", (n) -> { this.setObservedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getObjectValue(OptOutsCarriedWebhookDataPhone::createFromDiscriminatorValue)); });
        deserializerMap.put("sources", (n) -> { this.setSources(n.getCollectionOfObjectValues(CarriedSourceWebhookData::createFromDiscriminatorValue)); });
        deserializerMap.put("via", (n) -> { this.setVia(n.getStringValue()); });
        return deserializerMap;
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
     * Gets the phone property value. The Contact&apos;s new number, on sms
     * @return a {@link OptOutsCarriedWebhookDataPhone}
     */
    @jakarta.annotation.Nullable
    public OptOutsCarriedWebhookDataPhone getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the sources property value. The Sending sources whose Unsubscribes were carried to the new destination
     * @return a {@link java.util.List<CarriedSourceWebhookData>}
     */
    @jakarta.annotation.Nullable
    public java.util.List<CarriedSourceWebhookData> getSources() {
        return this.backingStore.get("sources");
    }
    /**
     * Gets the via property value. How they came: `address_change`
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getVia() {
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
        writer.writeOffsetDateTimeValue("observedAt", this.getObservedAt());
        writer.writeObjectValue("phone", this.getPhone());
        writer.writeCollectionOfObjectValues("sources", this.getSources());
        writer.writeStringValue("via", this.getVia());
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
     * Sets the email property value. The Contact&apos;s new address, on email
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final OptOutsCarriedWebhookDataEmail value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the observedAt property value. The observedAt property
     * @param value Value to set for the observedAt property.
     */
    public void setObservedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("observedAt", value);
    }
    /**
     * Sets the phone property value. The Contact&apos;s new number, on sms
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final OptOutsCarriedWebhookDataPhone value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the sources property value. The Sending sources whose Unsubscribes were carried to the new destination
     * @param value Value to set for the sources property.
     */
    public void setSources(@jakarta.annotation.Nullable final java.util.List<CarriedSourceWebhookData> value) {
        this.backingStore.set("sources", value);
    }
    /**
     * Sets the via property value. How they came: `address_change`
     * @param value Value to set for the via property.
     */
    public void setVia(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("via", value);
    }
    /**
     * Composed type wrapper for classes {@link OptOutsCarriedWebhookDataEmailMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class OptOutsCarriedWebhookDataEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link OptOutsCarriedWebhookDataEmail} and sets the default values.
         */
        public OptOutsCarriedWebhookDataEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link OptOutsCarriedWebhookDataEmail}
         */
        @jakarta.annotation.Nonnull
        public static OptOutsCarriedWebhookDataEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final OptOutsCarriedWebhookDataEmail result = new OptOutsCarriedWebhookDataEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setOptOutsCarriedWebhookDataEmailMember1(new OptOutsCarriedWebhookDataEmailMember1());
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
            if (this.getOptOutsCarriedWebhookDataEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getOptOutsCarriedWebhookDataEmailMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the OptOutsCarriedWebhookData_emailMember1 property value. Composed type representation for type {@link OptOutsCarriedWebhookDataEmailMember1}
         * @return a {@link OptOutsCarriedWebhookDataEmailMember1}
         */
        @jakarta.annotation.Nullable
        public OptOutsCarriedWebhookDataEmailMember1 getOptOutsCarriedWebhookDataEmailMember1() {
            return this.backingStore.get("optOutsCarriedWebhookDataEmailMember1");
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
                writer.writeObjectValue(null, this.getOptOutsCarriedWebhookDataEmailMember1());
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
         * Sets the OptOutsCarriedWebhookData_emailMember1 property value. Composed type representation for type {@link OptOutsCarriedWebhookDataEmailMember1}
         * @param value Value to set for the OptOutsCarriedWebhookData_emailMember1 property.
         */
        public void setOptOutsCarriedWebhookDataEmailMember1(@jakarta.annotation.Nullable final OptOutsCarriedWebhookDataEmailMember1 value) {
            this.backingStore.set("optOutsCarriedWebhookDataEmailMember1", value);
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
     * Composed type wrapper for classes {@link OptOutsCarriedWebhookDataPhoneMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class OptOutsCarriedWebhookDataPhone implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link OptOutsCarriedWebhookDataPhone} and sets the default values.
         */
        public OptOutsCarriedWebhookDataPhone() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link OptOutsCarriedWebhookDataPhone}
         */
        @jakarta.annotation.Nonnull
        public static OptOutsCarriedWebhookDataPhone createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final OptOutsCarriedWebhookDataPhone result = new OptOutsCarriedWebhookDataPhone();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setOptOutsCarriedWebhookDataPhoneMember1(new OptOutsCarriedWebhookDataPhoneMember1());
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
            if (this.getOptOutsCarriedWebhookDataPhoneMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getOptOutsCarriedWebhookDataPhoneMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the OptOutsCarriedWebhookData_phoneMember1 property value. Composed type representation for type {@link OptOutsCarriedWebhookDataPhoneMember1}
         * @return a {@link OptOutsCarriedWebhookDataPhoneMember1}
         */
        @jakarta.annotation.Nullable
        public OptOutsCarriedWebhookDataPhoneMember1 getOptOutsCarriedWebhookDataPhoneMember1() {
            return this.backingStore.get("optOutsCarriedWebhookDataPhoneMember1");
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
                writer.writeObjectValue(null, this.getOptOutsCarriedWebhookDataPhoneMember1());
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
         * Sets the OptOutsCarriedWebhookData_phoneMember1 property value. Composed type representation for type {@link OptOutsCarriedWebhookDataPhoneMember1}
         * @param value Value to set for the OptOutsCarriedWebhookData_phoneMember1 property.
         */
        public void setOptOutsCarriedWebhookDataPhoneMember1(@jakarta.annotation.Nullable final OptOutsCarriedWebhookDataPhoneMember1 value) {
            this.backingStore.set("optOutsCarriedWebhookDataPhoneMember1", value);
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
