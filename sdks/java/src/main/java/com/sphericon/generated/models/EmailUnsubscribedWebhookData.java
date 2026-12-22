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
 * The data of `email.unsubscribed`: an email&apos;s data, which names the Topic when the address left one (ADR 0276). `sendingSource` is then `topic`, and `broadcastId` and `automationId` go on naming the message whose link was used, when there was one
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EmailUnsubscribedWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EmailUnsubscribedWebhookData} and sets the default values.
     */
    public EmailUnsubscribedWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EmailUnsubscribedWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static EmailUnsubscribedWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EmailUnsubscribedWebhookData();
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
     * Gets the automationId property value. The Automation the email came from; null for any other email
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getAutomationId() {
        return this.backingStore.get("automationId");
    }
    /**
     * Gets the automationStep property value. The Automation message&apos;s version and Step; null for any other email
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
     * Gets the broadcastId property value. The Broadcast the email came from; null for any other email
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getBroadcastId() {
        return this.backingStore.get("broadcastId");
    }
    /**
     * Gets the captured property value. Whether the email went to a sender that delivers nowhere outside (a Test inbox)
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCaptured() {
        return this.backingStore.get("captured");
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
     * Gets the email property value. The address the email went to
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getEmail() {
        return this.backingStore.get("email");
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
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getStringValue()); });
        deserializerMap.put("machine", (n) -> { this.setMachine(n.getBooleanValue()); });
        deserializerMap.put("observedAt", (n) -> { this.setObservedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("outboundMessageId", (n) -> { this.setOutboundMessageId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("providerMessageId", (n) -> { this.setProviderMessageId(n.getObjectValue(EmailUnsubscribedWebhookDataProviderMessageId::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingDomain", (n) -> { this.setSendingDomain(n.getObjectValue(EmailUnsubscribedWebhookDataSendingDomain::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getEnumValue(SendingSourceKind::forValue)); });
        deserializerMap.put("surface", (n) -> { this.setSurface(n.getEnumValue(MessageSurface::forValue)); });
        deserializerMap.put("topicId", (n) -> { this.setTopicId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("url", (n) -> { this.setUrl(n.getObjectValue(EmailUnsubscribedWebhookDataUrl::createFromDiscriminatorValue)); });
        deserializerMap.put("via", (n) -> { this.setVia(n.getEnumValue(OptOutVia::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the machine property value. Whether software, not the person, opened or clicked
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getMachine() {
        return this.backingStore.get("machine");
    }
    /**
     * Gets the observedAt property value. When the provider or the tracker observed it; null when it was not observed apart from the event
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getObservedAt() {
        return this.backingStore.get("observedAt");
    }
    /**
     * Gets the outboundMessageId property value. The Message the event is about
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getOutboundMessageId() {
        return this.backingStore.get("outboundMessageId");
    }
    /**
     * Gets the providerMessageId property value. The provider&apos;s id of the message
     * @return a {@link EmailUnsubscribedWebhookDataProviderMessageId}
     */
    @jakarta.annotation.Nullable
    public EmailUnsubscribedWebhookDataProviderMessageId getProviderMessageId() {
        return this.backingStore.get("providerMessageId");
    }
    /**
     * Gets the sendingDomain property value. The Sending domain the email was sent from
     * @return a {@link EmailUnsubscribedWebhookDataSendingDomain}
     */
    @jakarta.annotation.Nullable
    public EmailUnsubscribedWebhookDataSendingDomain getSendingDomain() {
        return this.backingStore.get("sendingDomain");
    }
    /**
     * Gets the sendingSource property value. The kind of the Sending source the email was sent under
     * @return a {@link SendingSourceKind}
     */
    @jakarta.annotation.Nullable
    public SendingSourceKind getSendingSource() {
        return this.backingStore.get("sendingSource");
    }
    /**
     * Gets the surface property value. The surface that sent the email
     * @return a {@link MessageSurface}
     */
    @jakarta.annotation.Nullable
    public MessageSurface getSurface() {
        return this.backingStore.get("surface");
    }
    /**
     * Gets the topicId property value. The Topic of a `topic` Sending source; null on every other kind
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getTopicId() {
        return this.backingStore.get("topicId");
    }
    /**
     * Gets the url property value. The link of a click; null for any other event
     * @return a {@link EmailUnsubscribedWebhookDataUrl}
     */
    @jakarta.annotation.Nullable
    public EmailUnsubscribedWebhookDataUrl getUrl() {
        return this.backingStore.get("url");
    }
    /**
     * Gets the via property value. How the person unsubscribed, on `email.unsubscribed`; null on every other event
     * @return a {@link OptOutVia}
     */
    @jakarta.annotation.Nullable
    public OptOutVia getVia() {
        return this.backingStore.get("via");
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
        writer.writeObjectValue("contactId", this.getContactId());
        writer.writeStringValue("email", this.getEmail());
        writer.writeBooleanValue("machine", this.getMachine());
        writer.writeObjectValue("observedAt", this.getObservedAt());
        writer.writeObjectValue("outboundMessageId", this.getOutboundMessageId());
        writer.writeObjectValue("providerMessageId", this.getProviderMessageId());
        writer.writeObjectValue("sendingDomain", this.getSendingDomain());
        writer.writeEnumValue("sendingSource", this.getSendingSource());
        writer.writeEnumValue("surface", this.getSurface());
        writer.writeObjectValue("topicId", this.getTopicId());
        writer.writeObjectValue("url", this.getUrl());
        writer.writeEnumValue("via", this.getVia());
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
     * Sets the automationId property value. The Automation the email came from; null for any other email
     * @param value Value to set for the automationId property.
     */
    public void setAutomationId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("automationId", value);
    }
    /**
     * Sets the automationStep property value. The Automation message&apos;s version and Step; null for any other email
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
     * Sets the broadcastId property value. The Broadcast the email came from; null for any other email
     * @param value Value to set for the broadcastId property.
     */
    public void setBroadcastId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("broadcastId", value);
    }
    /**
     * Sets the captured property value. Whether the email went to a sender that delivers nowhere outside (a Test inbox)
     * @param value Value to set for the captured property.
     */
    public void setCaptured(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("captured", value);
    }
    /**
     * Sets the contactId property value. The contactId property
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the email property value. The address the email went to
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the machine property value. Whether software, not the person, opened or clicked
     * @param value Value to set for the machine property.
     */
    public void setMachine(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("machine", value);
    }
    /**
     * Sets the observedAt property value. When the provider or the tracker observed it; null when it was not observed apart from the event
     * @param value Value to set for the observedAt property.
     */
    public void setObservedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("observedAt", value);
    }
    /**
     * Sets the outboundMessageId property value. The Message the event is about
     * @param value Value to set for the outboundMessageId property.
     */
    public void setOutboundMessageId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("outboundMessageId", value);
    }
    /**
     * Sets the providerMessageId property value. The provider&apos;s id of the message
     * @param value Value to set for the providerMessageId property.
     */
    public void setProviderMessageId(@jakarta.annotation.Nullable final EmailUnsubscribedWebhookDataProviderMessageId value) {
        this.backingStore.set("providerMessageId", value);
    }
    /**
     * Sets the sendingDomain property value. The Sending domain the email was sent from
     * @param value Value to set for the sendingDomain property.
     */
    public void setSendingDomain(@jakarta.annotation.Nullable final EmailUnsubscribedWebhookDataSendingDomain value) {
        this.backingStore.set("sendingDomain", value);
    }
    /**
     * Sets the sendingSource property value. The kind of the Sending source the email was sent under
     * @param value Value to set for the sendingSource property.
     */
    public void setSendingSource(@jakarta.annotation.Nullable final SendingSourceKind value) {
        this.backingStore.set("sendingSource", value);
    }
    /**
     * Sets the surface property value. The surface that sent the email
     * @param value Value to set for the surface property.
     */
    public void setSurface(@jakarta.annotation.Nullable final MessageSurface value) {
        this.backingStore.set("surface", value);
    }
    /**
     * Sets the topicId property value. The Topic of a `topic` Sending source; null on every other kind
     * @param value Value to set for the topicId property.
     */
    public void setTopicId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("topicId", value);
    }
    /**
     * Sets the url property value. The link of a click; null for any other event
     * @param value Value to set for the url property.
     */
    public void setUrl(@jakarta.annotation.Nullable final EmailUnsubscribedWebhookDataUrl value) {
        this.backingStore.set("url", value);
    }
    /**
     * Sets the via property value. How the person unsubscribed, on `email.unsubscribed`; null on every other event
     * @param value Value to set for the via property.
     */
    public void setVia(@jakarta.annotation.Nullable final OptOutVia value) {
        this.backingStore.set("via", value);
    }
    /**
     * Composed type wrapper for classes {@link EmailUnsubscribedWebhookDataProviderMessageIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailUnsubscribedWebhookDataProviderMessageId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailUnsubscribedWebhookDataProviderMessageId} and sets the default values.
         */
        public EmailUnsubscribedWebhookDataProviderMessageId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailUnsubscribedWebhookDataProviderMessageId}
         */
        @jakarta.annotation.Nonnull
        public static EmailUnsubscribedWebhookDataProviderMessageId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailUnsubscribedWebhookDataProviderMessageId result = new EmailUnsubscribedWebhookDataProviderMessageId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailUnsubscribedWebhookDataProviderMessageIdMember1(new EmailUnsubscribedWebhookDataProviderMessageIdMember1());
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
         * Gets the EmailUnsubscribedWebhookData_providerMessageIdMember1 property value. Composed type representation for type {@link EmailUnsubscribedWebhookDataProviderMessageIdMember1}
         * @return a {@link EmailUnsubscribedWebhookDataProviderMessageIdMember1}
         */
        @jakarta.annotation.Nullable
        public EmailUnsubscribedWebhookDataProviderMessageIdMember1 getEmailUnsubscribedWebhookDataProviderMessageIdMember1() {
            return this.backingStore.get("emailUnsubscribedWebhookDataProviderMessageIdMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailUnsubscribedWebhookDataProviderMessageIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailUnsubscribedWebhookDataProviderMessageIdMember1());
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
                writer.writeObjectValue(null, this.getEmailUnsubscribedWebhookDataProviderMessageIdMember1());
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
         * Sets the EmailUnsubscribedWebhookData_providerMessageIdMember1 property value. Composed type representation for type {@link EmailUnsubscribedWebhookDataProviderMessageIdMember1}
         * @param value Value to set for the EmailUnsubscribedWebhookData_providerMessageIdMember1 property.
         */
        public void setEmailUnsubscribedWebhookDataProviderMessageIdMember1(@jakarta.annotation.Nullable final EmailUnsubscribedWebhookDataProviderMessageIdMember1 value) {
            this.backingStore.set("emailUnsubscribedWebhookDataProviderMessageIdMember1", value);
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
     * Composed type wrapper for classes {@link EmailUnsubscribedWebhookDataSendingDomainMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailUnsubscribedWebhookDataSendingDomain implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailUnsubscribedWebhookDataSendingDomain} and sets the default values.
         */
        public EmailUnsubscribedWebhookDataSendingDomain() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailUnsubscribedWebhookDataSendingDomain}
         */
        @jakarta.annotation.Nonnull
        public static EmailUnsubscribedWebhookDataSendingDomain createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailUnsubscribedWebhookDataSendingDomain result = new EmailUnsubscribedWebhookDataSendingDomain();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailUnsubscribedWebhookDataSendingDomainMember1(new EmailUnsubscribedWebhookDataSendingDomainMember1());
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
         * Gets the EmailUnsubscribedWebhookData_sendingDomainMember1 property value. Composed type representation for type {@link EmailUnsubscribedWebhookDataSendingDomainMember1}
         * @return a {@link EmailUnsubscribedWebhookDataSendingDomainMember1}
         */
        @jakarta.annotation.Nullable
        public EmailUnsubscribedWebhookDataSendingDomainMember1 getEmailUnsubscribedWebhookDataSendingDomainMember1() {
            return this.backingStore.get("emailUnsubscribedWebhookDataSendingDomainMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailUnsubscribedWebhookDataSendingDomainMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailUnsubscribedWebhookDataSendingDomainMember1());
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
                writer.writeObjectValue(null, this.getEmailUnsubscribedWebhookDataSendingDomainMember1());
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
         * Sets the EmailUnsubscribedWebhookData_sendingDomainMember1 property value. Composed type representation for type {@link EmailUnsubscribedWebhookDataSendingDomainMember1}
         * @param value Value to set for the EmailUnsubscribedWebhookData_sendingDomainMember1 property.
         */
        public void setEmailUnsubscribedWebhookDataSendingDomainMember1(@jakarta.annotation.Nullable final EmailUnsubscribedWebhookDataSendingDomainMember1 value) {
            this.backingStore.set("emailUnsubscribedWebhookDataSendingDomainMember1", value);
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
     * Composed type wrapper for classes {@link EmailUnsubscribedWebhookDataUrlMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailUnsubscribedWebhookDataUrl implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailUnsubscribedWebhookDataUrl} and sets the default values.
         */
        public EmailUnsubscribedWebhookDataUrl() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailUnsubscribedWebhookDataUrl}
         */
        @jakarta.annotation.Nonnull
        public static EmailUnsubscribedWebhookDataUrl createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailUnsubscribedWebhookDataUrl result = new EmailUnsubscribedWebhookDataUrl();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailUnsubscribedWebhookDataUrlMember1(new EmailUnsubscribedWebhookDataUrlMember1());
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
         * Gets the EmailUnsubscribedWebhookData_urlMember1 property value. Composed type representation for type {@link EmailUnsubscribedWebhookDataUrlMember1}
         * @return a {@link EmailUnsubscribedWebhookDataUrlMember1}
         */
        @jakarta.annotation.Nullable
        public EmailUnsubscribedWebhookDataUrlMember1 getEmailUnsubscribedWebhookDataUrlMember1() {
            return this.backingStore.get("emailUnsubscribedWebhookDataUrlMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailUnsubscribedWebhookDataUrlMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailUnsubscribedWebhookDataUrlMember1());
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
                writer.writeObjectValue(null, this.getEmailUnsubscribedWebhookDataUrlMember1());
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
         * Sets the EmailUnsubscribedWebhookData_urlMember1 property value. Composed type representation for type {@link EmailUnsubscribedWebhookDataUrlMember1}
         * @param value Value to set for the EmailUnsubscribedWebhookData_urlMember1 property.
         */
        public void setEmailUnsubscribedWebhookDataUrlMember1(@jakarta.annotation.Nullable final EmailUnsubscribedWebhookDataUrlMember1 value) {
            this.backingStore.set("emailUnsubscribedWebhookDataUrlMember1", value);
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
