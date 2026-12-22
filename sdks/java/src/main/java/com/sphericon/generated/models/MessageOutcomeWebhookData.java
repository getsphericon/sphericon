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
 * The final outcome of one logical Outbound message.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class MessageOutcomeWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link MessageOutcomeWebhookData} and sets the default values.
     */
    public MessageOutcomeWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link MessageOutcomeWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static MessageOutcomeWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new MessageOutcomeWebhookData();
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
     * Gets the automationId property value. The automationId property
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getAutomationId() {
        return this.backingStore.get("automationId");
    }
    /**
     * Gets the automationStep property value. The automationStep property
     * @return a {@link WebhookAutomationStep}
     */
    @jakarta.annotation.Nullable
    public WebhookAutomationStep getAutomationStep() {
        return this.backingStore.get("automationStep");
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
     * Gets the broadcastId property value. The broadcastId property
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getBroadcastId() {
        return this.backingStore.get("broadcastId");
    }
    /**
     * Gets the captured property value. The captured property
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCaptured() {
        return this.backingStore.get("captured");
    }
    /**
     * Gets the channel property value. A Channel a Contact has a Channel state on
     * @return a {@link ChannelStateChannel}
     */
    @jakarta.annotation.Nullable
    public ChannelStateChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the contactId property value. The contactId property
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the destination property value. The destination property
     * @return a {@link MessageOutcomeWebhookDataDestination}
     */
    @jakarta.annotation.Nullable
    public MessageOutcomeWebhookDataDestination getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * Gets the email property value. The email property
     * @return a {@link MessageOutcomeWebhookDataEmail}
     */
    @jakarta.annotation.Nullable
    public MessageOutcomeWebhookDataEmail getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * Gets the enrollmentId property value. The enrollmentId property
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getEnrollmentId() {
        return this.backingStore.get("enrollmentId");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(16);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("automationStep", (n) -> { this.setAutomationStep(n.getObjectValue(WebhookAutomationStep::createFromDiscriminatorValue)); });
        deserializerMap.put("broadcastId", (n) -> { this.setBroadcastId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getBooleanValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(ChannelStateChannel::forValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getObjectValue(MessageOutcomeWebhookDataDestination::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(MessageOutcomeWebhookDataEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("enrollmentId", (n) -> { this.setEnrollmentId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("outboundMessageId", (n) -> { this.setOutboundMessageId(n.getStringValue()); });
        deserializerMap.put("providerMessageId", (n) -> { this.setProviderMessageId(n.getObjectValue(MessageOutcomeWebhookDataProviderMessageId::createFromDiscriminatorValue)); });
        deserializerMap.put("reason", (n) -> { this.setReason(n.getEnumValue(MessageOutcomeReason::forValue)); });
        deserializerMap.put("sendingDomain", (n) -> { this.setSendingDomain(n.getObjectValue(MessageOutcomeWebhookDataSendingDomain::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getEnumValue(SendingSourceKind::forValue)); });
        deserializerMap.put("surface", (n) -> { this.setSurface(n.getEnumValue(MessageSurface::forValue)); });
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
     * Gets the outboundMessageId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getOutboundMessageId() {
        return this.backingStore.get("outboundMessageId");
    }
    /**
     * Gets the providerMessageId property value. The providerMessageId property
     * @return a {@link MessageOutcomeWebhookDataProviderMessageId}
     */
    @jakarta.annotation.Nullable
    public MessageOutcomeWebhookDataProviderMessageId getProviderMessageId() {
        return this.backingStore.get("providerMessageId");
    }
    /**
     * Gets the reason property value. The reason property
     * @return a {@link MessageOutcomeReason}
     */
    @jakarta.annotation.Nullable
    public MessageOutcomeReason getReason() {
        return this.backingStore.get("reason");
    }
    /**
     * Gets the sendingDomain property value. The sendingDomain property
     * @return a {@link MessageOutcomeWebhookDataSendingDomain}
     */
    @jakarta.annotation.Nullable
    public MessageOutcomeWebhookDataSendingDomain getSendingDomain() {
        return this.backingStore.get("sendingDomain");
    }
    /**
     * Gets the sendingSource property value. The sendingSource property
     * @return a {@link SendingSourceKind}
     */
    @jakarta.annotation.Nullable
    public SendingSourceKind getSendingSource() {
        return this.backingStore.get("sendingSource");
    }
    /**
     * Gets the surface property value. The part of the product that asked for a send: the kind of its Outbound message, or a Test send
     * @return a {@link MessageSurface}
     */
    @jakarta.annotation.Nullable
    public MessageSurface getSurface() {
        return this.backingStore.get("surface");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("automationId", this.getAutomationId());
        writer.writeObjectValue("automationStep", this.getAutomationStep());
        writer.writeObjectValue("broadcastId", this.getBroadcastId());
        writer.writeBooleanValue("captured", this.getCaptured());
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("contactId", this.getContactId());
        writer.writeObjectValue("destination", this.getDestination());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeObjectValue("enrollmentId", this.getEnrollmentId());
        writer.writeObjectValue("integrationId", this.getIntegrationId());
        writer.writeStringValue("outboundMessageId", this.getOutboundMessageId());
        writer.writeObjectValue("providerMessageId", this.getProviderMessageId());
        writer.writeEnumValue("reason", this.getReason());
        writer.writeObjectValue("sendingDomain", this.getSendingDomain());
        writer.writeEnumValue("sendingSource", this.getSendingSource());
        writer.writeEnumValue("surface", this.getSurface());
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
     * Sets the automationId property value. The automationId property
     * @param value Value to set for the automationId property.
     */
    public void setAutomationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("automationId", value);
    }
    /**
     * Sets the automationStep property value. The automationStep property
     * @param value Value to set for the automationStep property.
     */
    public void setAutomationStep(@jakarta.annotation.Nullable final WebhookAutomationStep value) {
        this.backingStore.set("automationStep", value);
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
     * Sets the broadcastId property value. The broadcastId property
     * @param value Value to set for the broadcastId property.
     */
    public void setBroadcastId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("broadcastId", value);
    }
    /**
     * Sets the captured property value. The captured property
     * @param value Value to set for the captured property.
     */
    public void setCaptured(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("captured", value);
    }
    /**
     * Sets the channel property value. A Channel a Contact has a Channel state on
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final ChannelStateChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the contactId property value. The contactId property
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the destination property value. The destination property
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final MessageOutcomeWebhookDataDestination value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the email property value. The email property
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final MessageOutcomeWebhookDataEmail value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the enrollmentId property value. The enrollmentId property
     * @param value Value to set for the enrollmentId property.
     */
    public void setEnrollmentId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("enrollmentId", value);
    }
    /**
     * Sets the integrationId property value. The integrationId property
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the outboundMessageId property value. A primary key, written as a decimal string so JavaScript never rounds it. The patternsays what a key is: positive and written without leading zeros, and eighteen digits is themost it reaches, so every id the schema admits fits a 64-bit integer. A malformed id isrefused as a 400 before a handler runs, and a client (or a fuzzer) can tell one from a validid without trying it.
     * @param value Value to set for the outboundMessageId property.
     */
    public void setOutboundMessageId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("outboundMessageId", value);
    }
    /**
     * Sets the providerMessageId property value. The providerMessageId property
     * @param value Value to set for the providerMessageId property.
     */
    public void setProviderMessageId(@jakarta.annotation.Nullable final MessageOutcomeWebhookDataProviderMessageId value) {
        this.backingStore.set("providerMessageId", value);
    }
    /**
     * Sets the reason property value. The reason property
     * @param value Value to set for the reason property.
     */
    public void setReason(@jakarta.annotation.Nullable final MessageOutcomeReason value) {
        this.backingStore.set("reason", value);
    }
    /**
     * Sets the sendingDomain property value. The sendingDomain property
     * @param value Value to set for the sendingDomain property.
     */
    public void setSendingDomain(@jakarta.annotation.Nullable final MessageOutcomeWebhookDataSendingDomain value) {
        this.backingStore.set("sendingDomain", value);
    }
    /**
     * Sets the sendingSource property value. The sendingSource property
     * @param value Value to set for the sendingSource property.
     */
    public void setSendingSource(@jakarta.annotation.Nullable final SendingSourceKind value) {
        this.backingStore.set("sendingSource", value);
    }
    /**
     * Sets the surface property value. The part of the product that asked for a send: the kind of its Outbound message, or a Test send
     * @param value Value to set for the surface property.
     */
    public void setSurface(@jakarta.annotation.Nullable final MessageSurface value) {
        this.backingStore.set("surface", value);
    }
    /**
     * Composed type wrapper for classes {@link MessageOutcomeWebhookDataDestinationMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageOutcomeWebhookDataDestination implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageOutcomeWebhookDataDestination} and sets the default values.
         */
        public MessageOutcomeWebhookDataDestination() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageOutcomeWebhookDataDestination}
         */
        @jakarta.annotation.Nonnull
        public static MessageOutcomeWebhookDataDestination createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageOutcomeWebhookDataDestination result = new MessageOutcomeWebhookDataDestination();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageOutcomeWebhookDataDestinationMember1(new MessageOutcomeWebhookDataDestinationMember1());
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
            if (this.getMessageOutcomeWebhookDataDestinationMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageOutcomeWebhookDataDestinationMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageOutcomeWebhookData_destinationMember1 property value. Composed type representation for type {@link MessageOutcomeWebhookDataDestinationMember1}
         * @return a {@link MessageOutcomeWebhookDataDestinationMember1}
         */
        @jakarta.annotation.Nullable
        public MessageOutcomeWebhookDataDestinationMember1 getMessageOutcomeWebhookDataDestinationMember1() {
            return this.backingStore.get("messageOutcomeWebhookDataDestinationMember1");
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
                writer.writeObjectValue(null, this.getMessageOutcomeWebhookDataDestinationMember1());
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
         * Sets the MessageOutcomeWebhookData_destinationMember1 property value. Composed type representation for type {@link MessageOutcomeWebhookDataDestinationMember1}
         * @param value Value to set for the MessageOutcomeWebhookData_destinationMember1 property.
         */
        public void setMessageOutcomeWebhookDataDestinationMember1(@jakarta.annotation.Nullable final MessageOutcomeWebhookDataDestinationMember1 value) {
            this.backingStore.set("messageOutcomeWebhookDataDestinationMember1", value);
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
     * Composed type wrapper for classes {@link MessageOutcomeWebhookDataEmailMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageOutcomeWebhookDataEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageOutcomeWebhookDataEmail} and sets the default values.
         */
        public MessageOutcomeWebhookDataEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageOutcomeWebhookDataEmail}
         */
        @jakarta.annotation.Nonnull
        public static MessageOutcomeWebhookDataEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageOutcomeWebhookDataEmail result = new MessageOutcomeWebhookDataEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageOutcomeWebhookDataEmailMember1(new MessageOutcomeWebhookDataEmailMember1());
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
            if (this.getMessageOutcomeWebhookDataEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageOutcomeWebhookDataEmailMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageOutcomeWebhookData_emailMember1 property value. Composed type representation for type {@link MessageOutcomeWebhookDataEmailMember1}
         * @return a {@link MessageOutcomeWebhookDataEmailMember1}
         */
        @jakarta.annotation.Nullable
        public MessageOutcomeWebhookDataEmailMember1 getMessageOutcomeWebhookDataEmailMember1() {
            return this.backingStore.get("messageOutcomeWebhookDataEmailMember1");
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
                writer.writeObjectValue(null, this.getMessageOutcomeWebhookDataEmailMember1());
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
         * Sets the MessageOutcomeWebhookData_emailMember1 property value. Composed type representation for type {@link MessageOutcomeWebhookDataEmailMember1}
         * @param value Value to set for the MessageOutcomeWebhookData_emailMember1 property.
         */
        public void setMessageOutcomeWebhookDataEmailMember1(@jakarta.annotation.Nullable final MessageOutcomeWebhookDataEmailMember1 value) {
            this.backingStore.set("messageOutcomeWebhookDataEmailMember1", value);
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
     * Composed type wrapper for classes {@link MessageOutcomeWebhookDataProviderMessageIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageOutcomeWebhookDataProviderMessageId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageOutcomeWebhookDataProviderMessageId} and sets the default values.
         */
        public MessageOutcomeWebhookDataProviderMessageId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageOutcomeWebhookDataProviderMessageId}
         */
        @jakarta.annotation.Nonnull
        public static MessageOutcomeWebhookDataProviderMessageId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageOutcomeWebhookDataProviderMessageId result = new MessageOutcomeWebhookDataProviderMessageId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageOutcomeWebhookDataProviderMessageIdMember1(new MessageOutcomeWebhookDataProviderMessageIdMember1());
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
            if (this.getMessageOutcomeWebhookDataProviderMessageIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageOutcomeWebhookDataProviderMessageIdMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageOutcomeWebhookData_providerMessageIdMember1 property value. Composed type representation for type {@link MessageOutcomeWebhookDataProviderMessageIdMember1}
         * @return a {@link MessageOutcomeWebhookDataProviderMessageIdMember1}
         */
        @jakarta.annotation.Nullable
        public MessageOutcomeWebhookDataProviderMessageIdMember1 getMessageOutcomeWebhookDataProviderMessageIdMember1() {
            return this.backingStore.get("messageOutcomeWebhookDataProviderMessageIdMember1");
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
                writer.writeObjectValue(null, this.getMessageOutcomeWebhookDataProviderMessageIdMember1());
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
         * Sets the MessageOutcomeWebhookData_providerMessageIdMember1 property value. Composed type representation for type {@link MessageOutcomeWebhookDataProviderMessageIdMember1}
         * @param value Value to set for the MessageOutcomeWebhookData_providerMessageIdMember1 property.
         */
        public void setMessageOutcomeWebhookDataProviderMessageIdMember1(@jakarta.annotation.Nullable final MessageOutcomeWebhookDataProviderMessageIdMember1 value) {
            this.backingStore.set("messageOutcomeWebhookDataProviderMessageIdMember1", value);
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
     * Composed type wrapper for classes {@link MessageOutcomeWebhookDataSendingDomainMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageOutcomeWebhookDataSendingDomain implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageOutcomeWebhookDataSendingDomain} and sets the default values.
         */
        public MessageOutcomeWebhookDataSendingDomain() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageOutcomeWebhookDataSendingDomain}
         */
        @jakarta.annotation.Nonnull
        public static MessageOutcomeWebhookDataSendingDomain createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageOutcomeWebhookDataSendingDomain result = new MessageOutcomeWebhookDataSendingDomain();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageOutcomeWebhookDataSendingDomainMember1(new MessageOutcomeWebhookDataSendingDomainMember1());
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
            if (this.getMessageOutcomeWebhookDataSendingDomainMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageOutcomeWebhookDataSendingDomainMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageOutcomeWebhookData_sendingDomainMember1 property value. Composed type representation for type {@link MessageOutcomeWebhookDataSendingDomainMember1}
         * @return a {@link MessageOutcomeWebhookDataSendingDomainMember1}
         */
        @jakarta.annotation.Nullable
        public MessageOutcomeWebhookDataSendingDomainMember1 getMessageOutcomeWebhookDataSendingDomainMember1() {
            return this.backingStore.get("messageOutcomeWebhookDataSendingDomainMember1");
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
                writer.writeObjectValue(null, this.getMessageOutcomeWebhookDataSendingDomainMember1());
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
         * Sets the MessageOutcomeWebhookData_sendingDomainMember1 property value. Composed type representation for type {@link MessageOutcomeWebhookDataSendingDomainMember1}
         * @param value Value to set for the MessageOutcomeWebhookData_sendingDomainMember1 property.
         */
        public void setMessageOutcomeWebhookDataSendingDomainMember1(@jakarta.annotation.Nullable final MessageOutcomeWebhookDataSendingDomainMember1 value) {
            this.backingStore.set("messageOutcomeWebhookDataSendingDomainMember1", value);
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
