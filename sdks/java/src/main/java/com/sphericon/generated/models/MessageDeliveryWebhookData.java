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
 * A delivery observation and the message references known when it was recorded.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class MessageDeliveryWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link MessageDeliveryWebhookData} and sets the default values.
     */
    public MessageDeliveryWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link MessageDeliveryWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static MessageDeliveryWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new MessageDeliveryWebhookData();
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
     * Gets the channel property value. Channels whose providers report final delivery.
     * @return a {@link MessageDeliveryChannel}
     */
    @jakarta.annotation.Nullable
    public MessageDeliveryChannel getChannel() {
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
     * @return a {@link MessageDeliveryWebhookDataDestination}
     */
    @jakarta.annotation.Nullable
    public MessageDeliveryWebhookDataDestination getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * Gets the email property value. The email property
     * @return a {@link MessageDeliveryWebhookDataEmail}
     */
    @jakarta.annotation.Nullable
    public MessageDeliveryWebhookDataEmail getEmail() {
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
     * Gets the errorCode property value. The provider&apos;s code of an undelivered text
     * @return a {@link MessageDeliveryWebhookDataErrorCode}
     */
    @jakarta.annotation.Nullable
    public MessageDeliveryWebhookDataErrorCode getErrorCode() {
        return this.backingStore.get("errorCode");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(18);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("automationStep", (n) -> { this.setAutomationStep(n.getObjectValue(WebhookAutomationStep::createFromDiscriminatorValue)); });
        deserializerMap.put("broadcastId", (n) -> { this.setBroadcastId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getBooleanValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(MessageDeliveryChannel::forValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getObjectValue(MessageDeliveryWebhookDataDestination::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(MessageDeliveryWebhookDataEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("enrollmentId", (n) -> { this.setEnrollmentId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("errorCode", (n) -> { this.setErrorCode(n.getObjectValue(MessageDeliveryWebhookDataErrorCode::createFromDiscriminatorValue)); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("observedAt", (n) -> { this.setObservedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("outboundMessageId", (n) -> { this.setOutboundMessageId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("providerMessageId", (n) -> { this.setProviderMessageId(n.getObjectValue(MessageDeliveryWebhookDataProviderMessageId::createFromDiscriminatorValue)); });
        deserializerMap.put("reason", (n) -> { this.setReason(n.getObjectValue(MessageDeliveryWebhookDataReason::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingDomain", (n) -> { this.setSendingDomain(n.getObjectValue(MessageDeliveryWebhookDataSendingDomain::createFromDiscriminatorValue)); });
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
     * Gets the observedAt property value. The observedAt property
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getObservedAt() {
        return this.backingStore.get("observedAt");
    }
    /**
     * Gets the outboundMessageId property value. The outboundMessageId property
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getOutboundMessageId() {
        return this.backingStore.get("outboundMessageId");
    }
    /**
     * Gets the providerMessageId property value. The providerMessageId property
     * @return a {@link MessageDeliveryWebhookDataProviderMessageId}
     */
    @jakarta.annotation.Nullable
    public MessageDeliveryWebhookDataProviderMessageId getProviderMessageId() {
        return this.backingStore.get("providerMessageId");
    }
    /**
     * Gets the reason property value. The reason property
     * @return a {@link MessageDeliveryWebhookDataReason}
     */
    @jakarta.annotation.Nullable
    public MessageDeliveryWebhookDataReason getReason() {
        return this.backingStore.get("reason");
    }
    /**
     * Gets the sendingDomain property value. The sendingDomain property
     * @return a {@link MessageDeliveryWebhookDataSendingDomain}
     */
    @jakarta.annotation.Nullable
    public MessageDeliveryWebhookDataSendingDomain getSendingDomain() {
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
     * Gets the surface property value. The surface property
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
        writer.writeObjectValue("errorCode", this.getErrorCode());
        writer.writeObjectValue("integrationId", this.getIntegrationId());
        writer.writeObjectValue("observedAt", this.getObservedAt());
        writer.writeObjectValue("outboundMessageId", this.getOutboundMessageId());
        writer.writeObjectValue("providerMessageId", this.getProviderMessageId());
        writer.writeObjectValue("reason", this.getReason());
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
     * Sets the channel property value. Channels whose providers report final delivery.
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final MessageDeliveryChannel value) {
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
    public void setDestination(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataDestination value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the email property value. The email property
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataEmail value) {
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
     * Sets the errorCode property value. The provider&apos;s code of an undelivered text
     * @param value Value to set for the errorCode property.
     */
    public void setErrorCode(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataErrorCode value) {
        this.backingStore.set("errorCode", value);
    }
    /**
     * Sets the integrationId property value. The integrationId property
     * @param value Value to set for the integrationId property.
     */
    public void setIntegrationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("integrationId", value);
    }
    /**
     * Sets the observedAt property value. The observedAt property
     * @param value Value to set for the observedAt property.
     */
    public void setObservedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("observedAt", value);
    }
    /**
     * Sets the outboundMessageId property value. The outboundMessageId property
     * @param value Value to set for the outboundMessageId property.
     */
    public void setOutboundMessageId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("outboundMessageId", value);
    }
    /**
     * Sets the providerMessageId property value. The providerMessageId property
     * @param value Value to set for the providerMessageId property.
     */
    public void setProviderMessageId(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataProviderMessageId value) {
        this.backingStore.set("providerMessageId", value);
    }
    /**
     * Sets the reason property value. The reason property
     * @param value Value to set for the reason property.
     */
    public void setReason(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataReason value) {
        this.backingStore.set("reason", value);
    }
    /**
     * Sets the sendingDomain property value. The sendingDomain property
     * @param value Value to set for the sendingDomain property.
     */
    public void setSendingDomain(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataSendingDomain value) {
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
     * Sets the surface property value. The surface property
     * @param value Value to set for the surface property.
     */
    public void setSurface(@jakarta.annotation.Nullable final MessageSurface value) {
        this.backingStore.set("surface", value);
    }
    /**
     * Composed type wrapper for classes {@link MessageDeliveryWebhookDataDestinationMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageDeliveryWebhookDataDestination implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageDeliveryWebhookDataDestination} and sets the default values.
         */
        public MessageDeliveryWebhookDataDestination() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageDeliveryWebhookDataDestination}
         */
        @jakarta.annotation.Nonnull
        public static MessageDeliveryWebhookDataDestination createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageDeliveryWebhookDataDestination result = new MessageDeliveryWebhookDataDestination();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageDeliveryWebhookDataDestinationMember1(new MessageDeliveryWebhookDataDestinationMember1());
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
            if (this.getMessageDeliveryWebhookDataDestinationMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageDeliveryWebhookDataDestinationMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageDeliveryWebhookData_destinationMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataDestinationMember1}
         * @return a {@link MessageDeliveryWebhookDataDestinationMember1}
         */
        @jakarta.annotation.Nullable
        public MessageDeliveryWebhookDataDestinationMember1 getMessageDeliveryWebhookDataDestinationMember1() {
            return this.backingStore.get("messageDeliveryWebhookDataDestinationMember1");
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
                writer.writeObjectValue(null, this.getMessageDeliveryWebhookDataDestinationMember1());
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
         * Sets the MessageDeliveryWebhookData_destinationMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataDestinationMember1}
         * @param value Value to set for the MessageDeliveryWebhookData_destinationMember1 property.
         */
        public void setMessageDeliveryWebhookDataDestinationMember1(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataDestinationMember1 value) {
            this.backingStore.set("messageDeliveryWebhookDataDestinationMember1", value);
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
     * Composed type wrapper for classes {@link MessageDeliveryWebhookDataEmailMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageDeliveryWebhookDataEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageDeliveryWebhookDataEmail} and sets the default values.
         */
        public MessageDeliveryWebhookDataEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageDeliveryWebhookDataEmail}
         */
        @jakarta.annotation.Nonnull
        public static MessageDeliveryWebhookDataEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageDeliveryWebhookDataEmail result = new MessageDeliveryWebhookDataEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageDeliveryWebhookDataEmailMember1(new MessageDeliveryWebhookDataEmailMember1());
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
            if (this.getMessageDeliveryWebhookDataEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageDeliveryWebhookDataEmailMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageDeliveryWebhookData_emailMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataEmailMember1}
         * @return a {@link MessageDeliveryWebhookDataEmailMember1}
         */
        @jakarta.annotation.Nullable
        public MessageDeliveryWebhookDataEmailMember1 getMessageDeliveryWebhookDataEmailMember1() {
            return this.backingStore.get("messageDeliveryWebhookDataEmailMember1");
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
                writer.writeObjectValue(null, this.getMessageDeliveryWebhookDataEmailMember1());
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
         * Sets the MessageDeliveryWebhookData_emailMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataEmailMember1}
         * @param value Value to set for the MessageDeliveryWebhookData_emailMember1 property.
         */
        public void setMessageDeliveryWebhookDataEmailMember1(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataEmailMember1 value) {
            this.backingStore.set("messageDeliveryWebhookDataEmailMember1", value);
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
     * Composed type wrapper for classes {@link MessageDeliveryWebhookDataErrorCodeMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageDeliveryWebhookDataErrorCode implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageDeliveryWebhookDataErrorCode} and sets the default values.
         */
        public MessageDeliveryWebhookDataErrorCode() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageDeliveryWebhookDataErrorCode}
         */
        @jakarta.annotation.Nonnull
        public static MessageDeliveryWebhookDataErrorCode createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageDeliveryWebhookDataErrorCode result = new MessageDeliveryWebhookDataErrorCode();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageDeliveryWebhookDataErrorCodeMember1(new MessageDeliveryWebhookDataErrorCodeMember1());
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
            if (this.getMessageDeliveryWebhookDataErrorCodeMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageDeliveryWebhookDataErrorCodeMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageDeliveryWebhookData_errorCodeMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataErrorCodeMember1}
         * @return a {@link MessageDeliveryWebhookDataErrorCodeMember1}
         */
        @jakarta.annotation.Nullable
        public MessageDeliveryWebhookDataErrorCodeMember1 getMessageDeliveryWebhookDataErrorCodeMember1() {
            return this.backingStore.get("messageDeliveryWebhookDataErrorCodeMember1");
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
                writer.writeObjectValue(null, this.getMessageDeliveryWebhookDataErrorCodeMember1());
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
         * Sets the MessageDeliveryWebhookData_errorCodeMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataErrorCodeMember1}
         * @param value Value to set for the MessageDeliveryWebhookData_errorCodeMember1 property.
         */
        public void setMessageDeliveryWebhookDataErrorCodeMember1(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataErrorCodeMember1 value) {
            this.backingStore.set("messageDeliveryWebhookDataErrorCodeMember1", value);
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
     * Composed type wrapper for classes {@link MessageDeliveryWebhookDataProviderMessageIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageDeliveryWebhookDataProviderMessageId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageDeliveryWebhookDataProviderMessageId} and sets the default values.
         */
        public MessageDeliveryWebhookDataProviderMessageId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageDeliveryWebhookDataProviderMessageId}
         */
        @jakarta.annotation.Nonnull
        public static MessageDeliveryWebhookDataProviderMessageId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageDeliveryWebhookDataProviderMessageId result = new MessageDeliveryWebhookDataProviderMessageId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageDeliveryWebhookDataProviderMessageIdMember1(new MessageDeliveryWebhookDataProviderMessageIdMember1());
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
            if (this.getMessageDeliveryWebhookDataProviderMessageIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageDeliveryWebhookDataProviderMessageIdMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageDeliveryWebhookData_providerMessageIdMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataProviderMessageIdMember1}
         * @return a {@link MessageDeliveryWebhookDataProviderMessageIdMember1}
         */
        @jakarta.annotation.Nullable
        public MessageDeliveryWebhookDataProviderMessageIdMember1 getMessageDeliveryWebhookDataProviderMessageIdMember1() {
            return this.backingStore.get("messageDeliveryWebhookDataProviderMessageIdMember1");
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
                writer.writeObjectValue(null, this.getMessageDeliveryWebhookDataProviderMessageIdMember1());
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
         * Sets the MessageDeliveryWebhookData_providerMessageIdMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataProviderMessageIdMember1}
         * @param value Value to set for the MessageDeliveryWebhookData_providerMessageIdMember1 property.
         */
        public void setMessageDeliveryWebhookDataProviderMessageIdMember1(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataProviderMessageIdMember1 value) {
            this.backingStore.set("messageDeliveryWebhookDataProviderMessageIdMember1", value);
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
     * Composed type wrapper for classes {@link MessageDeliveryWebhookDataReasonMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageDeliveryWebhookDataReason implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageDeliveryWebhookDataReason} and sets the default values.
         */
        public MessageDeliveryWebhookDataReason() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageDeliveryWebhookDataReason}
         */
        @jakarta.annotation.Nonnull
        public static MessageDeliveryWebhookDataReason createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageDeliveryWebhookDataReason result = new MessageDeliveryWebhookDataReason();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageDeliveryWebhookDataReasonMember1(new MessageDeliveryWebhookDataReasonMember1());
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
            if (this.getMessageDeliveryWebhookDataReasonMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageDeliveryWebhookDataReasonMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageDeliveryWebhookData_reasonMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataReasonMember1}
         * @return a {@link MessageDeliveryWebhookDataReasonMember1}
         */
        @jakarta.annotation.Nullable
        public MessageDeliveryWebhookDataReasonMember1 getMessageDeliveryWebhookDataReasonMember1() {
            return this.backingStore.get("messageDeliveryWebhookDataReasonMember1");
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
                writer.writeObjectValue(null, this.getMessageDeliveryWebhookDataReasonMember1());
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
         * Sets the MessageDeliveryWebhookData_reasonMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataReasonMember1}
         * @param value Value to set for the MessageDeliveryWebhookData_reasonMember1 property.
         */
        public void setMessageDeliveryWebhookDataReasonMember1(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataReasonMember1 value) {
            this.backingStore.set("messageDeliveryWebhookDataReasonMember1", value);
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
     * Composed type wrapper for classes {@link MessageDeliveryWebhookDataSendingDomainMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageDeliveryWebhookDataSendingDomain implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageDeliveryWebhookDataSendingDomain} and sets the default values.
         */
        public MessageDeliveryWebhookDataSendingDomain() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageDeliveryWebhookDataSendingDomain}
         */
        @jakarta.annotation.Nonnull
        public static MessageDeliveryWebhookDataSendingDomain createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageDeliveryWebhookDataSendingDomain result = new MessageDeliveryWebhookDataSendingDomain();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageDeliveryWebhookDataSendingDomainMember1(new MessageDeliveryWebhookDataSendingDomainMember1());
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
            if (this.getMessageDeliveryWebhookDataSendingDomainMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageDeliveryWebhookDataSendingDomainMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageDeliveryWebhookData_sendingDomainMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataSendingDomainMember1}
         * @return a {@link MessageDeliveryWebhookDataSendingDomainMember1}
         */
        @jakarta.annotation.Nullable
        public MessageDeliveryWebhookDataSendingDomainMember1 getMessageDeliveryWebhookDataSendingDomainMember1() {
            return this.backingStore.get("messageDeliveryWebhookDataSendingDomainMember1");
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
                writer.writeObjectValue(null, this.getMessageDeliveryWebhookDataSendingDomainMember1());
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
         * Sets the MessageDeliveryWebhookData_sendingDomainMember1 property value. Composed type representation for type {@link MessageDeliveryWebhookDataSendingDomainMember1}
         * @param value Value to set for the MessageDeliveryWebhookData_sendingDomainMember1 property.
         */
        public void setMessageDeliveryWebhookDataSendingDomainMember1(@jakarta.annotation.Nullable final MessageDeliveryWebhookDataSendingDomainMember1 value) {
            this.backingStore.set("messageDeliveryWebhookDataSendingDomainMember1", value);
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
