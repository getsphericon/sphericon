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
 * A tracked link visit correlated with its Outbound message.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class MessageClickWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link MessageClickWebhookData} and sets the default values.
     */
    public MessageClickWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link MessageClickWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static MessageClickWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new MessageClickWebhookData();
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
     * Gets the destination property value. Where the message went: an email address, a phone number in E.164, or a Telegram user ID
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * Gets the email property value. The email property
     * @return a {@link MessageClickWebhookDataEmail}
     */
    @jakarta.annotation.Nullable
    public MessageClickWebhookDataEmail getEmail() {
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(17);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("automationStep", (n) -> { this.setAutomationStep(n.getObjectValue(WebhookAutomationStep::createFromDiscriminatorValue)); });
        deserializerMap.put("broadcastId", (n) -> { this.setBroadcastId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(ChannelStateChannel::forValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getStringValue()); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(MessageClickWebhookDataEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("enrollmentId", (n) -> { this.setEnrollmentId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("integrationId", (n) -> { this.setIntegrationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("machine", (n) -> { this.setMachine(n.getBooleanValue()); });
        deserializerMap.put("observedAt", (n) -> { this.setObservedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("outboundMessageId", (n) -> { this.setOutboundMessageId(n.getStringValue()); });
        deserializerMap.put("providerMessageId", (n) -> { this.setProviderMessageId(n.getObjectValue(MessageClickWebhookDataProviderMessageId::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingDomain", (n) -> { this.setSendingDomain(n.getObjectValue(MessageClickWebhookDataSendingDomain::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getEnumValue(SendingSourceKind::forValue)); });
        deserializerMap.put("surface", (n) -> { this.setSurface(n.getEnumValue(MessageSurface::forValue)); });
        deserializerMap.put("url", (n) -> { this.setUrl(n.getStringValue()); });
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
     * Gets the machine property value. Whether software, not the person, clicked
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getMachine() {
        return this.backingStore.get("machine");
    }
    /**
     * Gets the observedAt property value. When the click was observed
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getObservedAt() {
        return this.backingStore.get("observedAt");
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
     * @return a {@link MessageClickWebhookDataProviderMessageId}
     */
    @jakarta.annotation.Nullable
    public MessageClickWebhookDataProviderMessageId getProviderMessageId() {
        return this.backingStore.get("providerMessageId");
    }
    /**
     * Gets the sendingDomain property value. The sendingDomain property
     * @return a {@link MessageClickWebhookDataSendingDomain}
     */
    @jakarta.annotation.Nullable
    public MessageClickWebhookDataSendingDomain getSendingDomain() {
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
     * Gets the url property value. The link&apos;s target
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getUrl() {
        return this.backingStore.get("url");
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
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("contactId", this.getContactId());
        writer.writeStringValue("destination", this.getDestination());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeObjectValue("enrollmentId", this.getEnrollmentId());
        writer.writeObjectValue("integrationId", this.getIntegrationId());
        writer.writeBooleanValue("machine", this.getMachine());
        writer.writeObjectValue("observedAt", this.getObservedAt());
        writer.writeStringValue("outboundMessageId", this.getOutboundMessageId());
        writer.writeObjectValue("providerMessageId", this.getProviderMessageId());
        writer.writeObjectValue("sendingDomain", this.getSendingDomain());
        writer.writeEnumValue("sendingSource", this.getSendingSource());
        writer.writeEnumValue("surface", this.getSurface());
        writer.writeStringValue("url", this.getUrl());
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
     * Sets the destination property value. Where the message went: an email address, a phone number in E.164, or a Telegram user ID
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the email property value. The email property
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final MessageClickWebhookDataEmail value) {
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
     * Sets the machine property value. Whether software, not the person, clicked
     * @param value Value to set for the machine property.
     */
    public void setMachine(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("machine", value);
    }
    /**
     * Sets the observedAt property value. When the click was observed
     * @param value Value to set for the observedAt property.
     */
    public void setObservedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("observedAt", value);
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
    public void setProviderMessageId(@jakarta.annotation.Nullable final MessageClickWebhookDataProviderMessageId value) {
        this.backingStore.set("providerMessageId", value);
    }
    /**
     * Sets the sendingDomain property value. The sendingDomain property
     * @param value Value to set for the sendingDomain property.
     */
    public void setSendingDomain(@jakarta.annotation.Nullable final MessageClickWebhookDataSendingDomain value) {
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
     * Sets the url property value. The link&apos;s target
     * @param value Value to set for the url property.
     */
    public void setUrl(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("url", value);
    }
    /**
     * Composed type wrapper for classes {@link MessageClickWebhookDataEmailMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageClickWebhookDataEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageClickWebhookDataEmail} and sets the default values.
         */
        public MessageClickWebhookDataEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageClickWebhookDataEmail}
         */
        @jakarta.annotation.Nonnull
        public static MessageClickWebhookDataEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageClickWebhookDataEmail result = new MessageClickWebhookDataEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageClickWebhookDataEmailMember1(new MessageClickWebhookDataEmailMember1());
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
            if (this.getMessageClickWebhookDataEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageClickWebhookDataEmailMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageClickWebhookData_emailMember1 property value. Composed type representation for type {@link MessageClickWebhookDataEmailMember1}
         * @return a {@link MessageClickWebhookDataEmailMember1}
         */
        @jakarta.annotation.Nullable
        public MessageClickWebhookDataEmailMember1 getMessageClickWebhookDataEmailMember1() {
            return this.backingStore.get("messageClickWebhookDataEmailMember1");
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
                writer.writeObjectValue(null, this.getMessageClickWebhookDataEmailMember1());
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
         * Sets the MessageClickWebhookData_emailMember1 property value. Composed type representation for type {@link MessageClickWebhookDataEmailMember1}
         * @param value Value to set for the MessageClickWebhookData_emailMember1 property.
         */
        public void setMessageClickWebhookDataEmailMember1(@jakarta.annotation.Nullable final MessageClickWebhookDataEmailMember1 value) {
            this.backingStore.set("messageClickWebhookDataEmailMember1", value);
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
     * Composed type wrapper for classes {@link MessageClickWebhookDataProviderMessageIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageClickWebhookDataProviderMessageId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageClickWebhookDataProviderMessageId} and sets the default values.
         */
        public MessageClickWebhookDataProviderMessageId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageClickWebhookDataProviderMessageId}
         */
        @jakarta.annotation.Nonnull
        public static MessageClickWebhookDataProviderMessageId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageClickWebhookDataProviderMessageId result = new MessageClickWebhookDataProviderMessageId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageClickWebhookDataProviderMessageIdMember1(new MessageClickWebhookDataProviderMessageIdMember1());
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
            if (this.getMessageClickWebhookDataProviderMessageIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageClickWebhookDataProviderMessageIdMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageClickWebhookData_providerMessageIdMember1 property value. Composed type representation for type {@link MessageClickWebhookDataProviderMessageIdMember1}
         * @return a {@link MessageClickWebhookDataProviderMessageIdMember1}
         */
        @jakarta.annotation.Nullable
        public MessageClickWebhookDataProviderMessageIdMember1 getMessageClickWebhookDataProviderMessageIdMember1() {
            return this.backingStore.get("messageClickWebhookDataProviderMessageIdMember1");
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
                writer.writeObjectValue(null, this.getMessageClickWebhookDataProviderMessageIdMember1());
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
         * Sets the MessageClickWebhookData_providerMessageIdMember1 property value. Composed type representation for type {@link MessageClickWebhookDataProviderMessageIdMember1}
         * @param value Value to set for the MessageClickWebhookData_providerMessageIdMember1 property.
         */
        public void setMessageClickWebhookDataProviderMessageIdMember1(@jakarta.annotation.Nullable final MessageClickWebhookDataProviderMessageIdMember1 value) {
            this.backingStore.set("messageClickWebhookDataProviderMessageIdMember1", value);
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
     * Composed type wrapper for classes {@link MessageClickWebhookDataSendingDomainMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageClickWebhookDataSendingDomain implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageClickWebhookDataSendingDomain} and sets the default values.
         */
        public MessageClickWebhookDataSendingDomain() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageClickWebhookDataSendingDomain}
         */
        @jakarta.annotation.Nonnull
        public static MessageClickWebhookDataSendingDomain createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageClickWebhookDataSendingDomain result = new MessageClickWebhookDataSendingDomain();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageClickWebhookDataSendingDomainMember1(new MessageClickWebhookDataSendingDomainMember1());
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
            if (this.getMessageClickWebhookDataSendingDomainMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageClickWebhookDataSendingDomainMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageClickWebhookData_sendingDomainMember1 property value. Composed type representation for type {@link MessageClickWebhookDataSendingDomainMember1}
         * @return a {@link MessageClickWebhookDataSendingDomainMember1}
         */
        @jakarta.annotation.Nullable
        public MessageClickWebhookDataSendingDomainMember1 getMessageClickWebhookDataSendingDomainMember1() {
            return this.backingStore.get("messageClickWebhookDataSendingDomainMember1");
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
                writer.writeObjectValue(null, this.getMessageClickWebhookDataSendingDomainMember1());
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
         * Sets the MessageClickWebhookData_sendingDomainMember1 property value. Composed type representation for type {@link MessageClickWebhookDataSendingDomainMember1}
         * @param value Value to set for the MessageClickWebhookData_sendingDomainMember1 property.
         */
        public void setMessageClickWebhookDataSendingDomainMember1(@jakarta.annotation.Nullable final MessageClickWebhookDataSendingDomainMember1 value) {
            this.backingStore.set("messageClickWebhookDataSendingDomainMember1", value);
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
