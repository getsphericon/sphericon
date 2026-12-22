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
 * The data of `email.delayed`, `email.dropped`, `email.bounced` and `email.complained`
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EmailDeliveryWebhookData implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EmailDeliveryWebhookData} and sets the default values.
     */
    public EmailDeliveryWebhookData() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EmailDeliveryWebhookData}
     */
    @jakarta.annotation.Nonnull
    public static EmailDeliveryWebhookData createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EmailDeliveryWebhookData();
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
     * Gets the backingStore property value. Stores model information.
     * @return a {@link BackingStore}
     */
    @jakarta.annotation.Nonnull
    public BackingStore getBackingStore() {
        return this.backingStore;
    }
    /**
     * Gets the bounceKind property value. `hard`, `soft` or `sender`, on a bounce. `sender` is a Sender rejection: the receiving side refused the sender or the message, not the address, as its status code says (subject 7 or 6, `x.3.4`, `x.2.3`, `x.1.7`, `x.1.8`); it suppresses no one and counts in no Bounce rate. The address is fine: do not delete it
     * @return a {@link BounceKind}
     */
    @jakarta.annotation.Nullable
    public BounceKind getBounceKind() {
        return this.backingStore.get("bounceKind");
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
     * Gets the captured property value. Whether the email went to a sender that delivers nowhere outside (a Test inbox)
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCaptured() {
        return this.backingStore.get("captured");
    }
    /**
     * Gets the contactId property value. The Contact of the address; null when the address belongs to no Contact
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(15);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("bounceKind", (n) -> { this.setBounceKind(n.getEnumValue(BounceKind::forValue)); });
        deserializerMap.put("broadcastId", (n) -> { this.setBroadcastId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getBooleanValue()); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getStringValue()); });
        deserializerMap.put("observedAt", (n) -> { this.setObservedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("outboundMessageId", (n) -> { this.setOutboundMessageId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("provider", (n) -> { this.setProvider(n.getObjectValue(EmailDeliveryWebhookDataProvider::createFromDiscriminatorValue)); });
        deserializerMap.put("providerMessageId", (n) -> { this.setProviderMessageId(n.getObjectValue(EmailDeliveryWebhookDataProviderMessageId::createFromDiscriminatorValue)); });
        deserializerMap.put("reason", (n) -> { this.setReason(n.getObjectValue(EmailDeliveryWebhookDataReason::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingDomain", (n) -> { this.setSendingDomain(n.getObjectValue(EmailDeliveryWebhookDataSendingDomain::createFromDiscriminatorValue)); });
        deserializerMap.put("sendingSource", (n) -> { this.setSendingSource(n.getEnumValue(SendingSourceKind::forValue)); });
        deserializerMap.put("statusCode", (n) -> { this.setStatusCode(n.getObjectValue(EmailDeliveryWebhookDataStatusCode::createFromDiscriminatorValue)); });
        deserializerMap.put("surface", (n) -> { this.setSurface(n.getEnumValue(MessageSurface::forValue)); });
        return deserializerMap;
    }
    /**
     * Gets the observedAt property value. When the provider observed it
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getObservedAt() {
        return this.backingStore.get("observedAt");
    }
    /**
     * Gets the outboundMessageId property value. The Message the report was linked to
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getOutboundMessageId() {
        return this.backingStore.get("outboundMessageId");
    }
    /**
     * Gets the provider property value. The provider that reported it, its id in the provider catalog
     * @return a {@link EmailDeliveryWebhookDataProvider}
     */
    @jakarta.annotation.Nullable
    public EmailDeliveryWebhookDataProvider getProvider() {
        return this.backingStore.get("provider");
    }
    /**
     * Gets the providerMessageId property value. The provider&apos;s id of the message
     * @return a {@link EmailDeliveryWebhookDataProviderMessageId}
     */
    @jakarta.annotation.Nullable
    public EmailDeliveryWebhookDataProviderMessageId getProviderMessageId() {
        return this.backingStore.get("providerMessageId");
    }
    /**
     * Gets the reason property value. The provider&apos;s short explanation of a bounce, delay or drop
     * @return a {@link EmailDeliveryWebhookDataReason}
     */
    @jakarta.annotation.Nullable
    public EmailDeliveryWebhookDataReason getReason() {
        return this.backingStore.get("reason");
    }
    /**
     * Gets the sendingDomain property value. The Sending domain the email was sent from
     * @return a {@link EmailDeliveryWebhookDataSendingDomain}
     */
    @jakarta.annotation.Nullable
    public EmailDeliveryWebhookDataSendingDomain getSendingDomain() {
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
     * Gets the statusCode property value. The RFC 3463 status code of a bounce
     * @return a {@link EmailDeliveryWebhookDataStatusCode}
     */
    @jakarta.annotation.Nullable
    public EmailDeliveryWebhookDataStatusCode getStatusCode() {
        return this.backingStore.get("statusCode");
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
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("automationId", this.getAutomationId());
        writer.writeEnumValue("bounceKind", this.getBounceKind());
        writer.writeObjectValue("broadcastId", this.getBroadcastId());
        writer.writeBooleanValue("captured", this.getCaptured());
        writer.writeObjectValue("contactId", this.getContactId());
        writer.writeStringValue("email", this.getEmail());
        writer.writeObjectValue("observedAt", this.getObservedAt());
        writer.writeObjectValue("outboundMessageId", this.getOutboundMessageId());
        writer.writeObjectValue("provider", this.getProvider());
        writer.writeObjectValue("providerMessageId", this.getProviderMessageId());
        writer.writeObjectValue("reason", this.getReason());
        writer.writeObjectValue("sendingDomain", this.getSendingDomain());
        writer.writeEnumValue("sendingSource", this.getSendingSource());
        writer.writeObjectValue("statusCode", this.getStatusCode());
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
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
    /**
     * Sets the bounceKind property value. `hard`, `soft` or `sender`, on a bounce. `sender` is a Sender rejection: the receiving side refused the sender or the message, not the address, as its status code says (subject 7 or 6, `x.3.4`, `x.2.3`, `x.1.7`, `x.1.8`); it suppresses no one and counts in no Bounce rate. The address is fine: do not delete it
     * @param value Value to set for the bounceKind property.
     */
    public void setBounceKind(@jakarta.annotation.Nullable final BounceKind value) {
        this.backingStore.set("bounceKind", value);
    }
    /**
     * Sets the broadcastId property value. The broadcastId property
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
     * Sets the contactId property value. The Contact of the address; null when the address belongs to no Contact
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
     * Sets the observedAt property value. When the provider observed it
     * @param value Value to set for the observedAt property.
     */
    public void setObservedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("observedAt", value);
    }
    /**
     * Sets the outboundMessageId property value. The Message the report was linked to
     * @param value Value to set for the outboundMessageId property.
     */
    public void setOutboundMessageId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("outboundMessageId", value);
    }
    /**
     * Sets the provider property value. The provider that reported it, its id in the provider catalog
     * @param value Value to set for the provider property.
     */
    public void setProvider(@jakarta.annotation.Nullable final EmailDeliveryWebhookDataProvider value) {
        this.backingStore.set("provider", value);
    }
    /**
     * Sets the providerMessageId property value. The provider&apos;s id of the message
     * @param value Value to set for the providerMessageId property.
     */
    public void setProviderMessageId(@jakarta.annotation.Nullable final EmailDeliveryWebhookDataProviderMessageId value) {
        this.backingStore.set("providerMessageId", value);
    }
    /**
     * Sets the reason property value. The provider&apos;s short explanation of a bounce, delay or drop
     * @param value Value to set for the reason property.
     */
    public void setReason(@jakarta.annotation.Nullable final EmailDeliveryWebhookDataReason value) {
        this.backingStore.set("reason", value);
    }
    /**
     * Sets the sendingDomain property value. The Sending domain the email was sent from
     * @param value Value to set for the sendingDomain property.
     */
    public void setSendingDomain(@jakarta.annotation.Nullable final EmailDeliveryWebhookDataSendingDomain value) {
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
     * Sets the statusCode property value. The RFC 3463 status code of a bounce
     * @param value Value to set for the statusCode property.
     */
    public void setStatusCode(@jakarta.annotation.Nullable final EmailDeliveryWebhookDataStatusCode value) {
        this.backingStore.set("statusCode", value);
    }
    /**
     * Sets the surface property value. The surface that sent the email
     * @param value Value to set for the surface property.
     */
    public void setSurface(@jakarta.annotation.Nullable final MessageSurface value) {
        this.backingStore.set("surface", value);
    }
    /**
     * Composed type wrapper for classes {@link EmailDeliveryWebhookDataProviderMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailDeliveryWebhookDataProvider implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailDeliveryWebhookDataProvider} and sets the default values.
         */
        public EmailDeliveryWebhookDataProvider() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailDeliveryWebhookDataProvider}
         */
        @jakarta.annotation.Nonnull
        public static EmailDeliveryWebhookDataProvider createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailDeliveryWebhookDataProvider result = new EmailDeliveryWebhookDataProvider();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailDeliveryWebhookDataProviderMember1(new EmailDeliveryWebhookDataProviderMember1());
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
         * Gets the EmailDeliveryWebhookData_providerMember1 property value. Composed type representation for type {@link EmailDeliveryWebhookDataProviderMember1}
         * @return a {@link EmailDeliveryWebhookDataProviderMember1}
         */
        @jakarta.annotation.Nullable
        public EmailDeliveryWebhookDataProviderMember1 getEmailDeliveryWebhookDataProviderMember1() {
            return this.backingStore.get("emailDeliveryWebhookDataProviderMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailDeliveryWebhookDataProviderMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailDeliveryWebhookDataProviderMember1());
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
                writer.writeObjectValue(null, this.getEmailDeliveryWebhookDataProviderMember1());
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
         * Sets the EmailDeliveryWebhookData_providerMember1 property value. Composed type representation for type {@link EmailDeliveryWebhookDataProviderMember1}
         * @param value Value to set for the EmailDeliveryWebhookData_providerMember1 property.
         */
        public void setEmailDeliveryWebhookDataProviderMember1(@jakarta.annotation.Nullable final EmailDeliveryWebhookDataProviderMember1 value) {
            this.backingStore.set("emailDeliveryWebhookDataProviderMember1", value);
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
     * Composed type wrapper for classes {@link EmailDeliveryWebhookDataProviderMessageIdMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailDeliveryWebhookDataProviderMessageId implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailDeliveryWebhookDataProviderMessageId} and sets the default values.
         */
        public EmailDeliveryWebhookDataProviderMessageId() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailDeliveryWebhookDataProviderMessageId}
         */
        @jakarta.annotation.Nonnull
        public static EmailDeliveryWebhookDataProviderMessageId createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailDeliveryWebhookDataProviderMessageId result = new EmailDeliveryWebhookDataProviderMessageId();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailDeliveryWebhookDataProviderMessageIdMember1(new EmailDeliveryWebhookDataProviderMessageIdMember1());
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
         * Gets the EmailDeliveryWebhookData_providerMessageIdMember1 property value. Composed type representation for type {@link EmailDeliveryWebhookDataProviderMessageIdMember1}
         * @return a {@link EmailDeliveryWebhookDataProviderMessageIdMember1}
         */
        @jakarta.annotation.Nullable
        public EmailDeliveryWebhookDataProviderMessageIdMember1 getEmailDeliveryWebhookDataProviderMessageIdMember1() {
            return this.backingStore.get("emailDeliveryWebhookDataProviderMessageIdMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailDeliveryWebhookDataProviderMessageIdMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailDeliveryWebhookDataProviderMessageIdMember1());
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
                writer.writeObjectValue(null, this.getEmailDeliveryWebhookDataProviderMessageIdMember1());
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
         * Sets the EmailDeliveryWebhookData_providerMessageIdMember1 property value. Composed type representation for type {@link EmailDeliveryWebhookDataProviderMessageIdMember1}
         * @param value Value to set for the EmailDeliveryWebhookData_providerMessageIdMember1 property.
         */
        public void setEmailDeliveryWebhookDataProviderMessageIdMember1(@jakarta.annotation.Nullable final EmailDeliveryWebhookDataProviderMessageIdMember1 value) {
            this.backingStore.set("emailDeliveryWebhookDataProviderMessageIdMember1", value);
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
     * Composed type wrapper for classes {@link EmailDeliveryWebhookDataReasonMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailDeliveryWebhookDataReason implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailDeliveryWebhookDataReason} and sets the default values.
         */
        public EmailDeliveryWebhookDataReason() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailDeliveryWebhookDataReason}
         */
        @jakarta.annotation.Nonnull
        public static EmailDeliveryWebhookDataReason createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailDeliveryWebhookDataReason result = new EmailDeliveryWebhookDataReason();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailDeliveryWebhookDataReasonMember1(new EmailDeliveryWebhookDataReasonMember1());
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
         * Gets the EmailDeliveryWebhookData_reasonMember1 property value. Composed type representation for type {@link EmailDeliveryWebhookDataReasonMember1}
         * @return a {@link EmailDeliveryWebhookDataReasonMember1}
         */
        @jakarta.annotation.Nullable
        public EmailDeliveryWebhookDataReasonMember1 getEmailDeliveryWebhookDataReasonMember1() {
            return this.backingStore.get("emailDeliveryWebhookDataReasonMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailDeliveryWebhookDataReasonMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailDeliveryWebhookDataReasonMember1());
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
                writer.writeObjectValue(null, this.getEmailDeliveryWebhookDataReasonMember1());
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
         * Sets the EmailDeliveryWebhookData_reasonMember1 property value. Composed type representation for type {@link EmailDeliveryWebhookDataReasonMember1}
         * @param value Value to set for the EmailDeliveryWebhookData_reasonMember1 property.
         */
        public void setEmailDeliveryWebhookDataReasonMember1(@jakarta.annotation.Nullable final EmailDeliveryWebhookDataReasonMember1 value) {
            this.backingStore.set("emailDeliveryWebhookDataReasonMember1", value);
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
     * Composed type wrapper for classes {@link EmailDeliveryWebhookDataSendingDomainMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailDeliveryWebhookDataSendingDomain implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailDeliveryWebhookDataSendingDomain} and sets the default values.
         */
        public EmailDeliveryWebhookDataSendingDomain() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailDeliveryWebhookDataSendingDomain}
         */
        @jakarta.annotation.Nonnull
        public static EmailDeliveryWebhookDataSendingDomain createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailDeliveryWebhookDataSendingDomain result = new EmailDeliveryWebhookDataSendingDomain();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailDeliveryWebhookDataSendingDomainMember1(new EmailDeliveryWebhookDataSendingDomainMember1());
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
         * Gets the EmailDeliveryWebhookData_sendingDomainMember1 property value. Composed type representation for type {@link EmailDeliveryWebhookDataSendingDomainMember1}
         * @return a {@link EmailDeliveryWebhookDataSendingDomainMember1}
         */
        @jakarta.annotation.Nullable
        public EmailDeliveryWebhookDataSendingDomainMember1 getEmailDeliveryWebhookDataSendingDomainMember1() {
            return this.backingStore.get("emailDeliveryWebhookDataSendingDomainMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailDeliveryWebhookDataSendingDomainMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailDeliveryWebhookDataSendingDomainMember1());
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
                writer.writeObjectValue(null, this.getEmailDeliveryWebhookDataSendingDomainMember1());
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
         * Sets the EmailDeliveryWebhookData_sendingDomainMember1 property value. Composed type representation for type {@link EmailDeliveryWebhookDataSendingDomainMember1}
         * @param value Value to set for the EmailDeliveryWebhookData_sendingDomainMember1 property.
         */
        public void setEmailDeliveryWebhookDataSendingDomainMember1(@jakarta.annotation.Nullable final EmailDeliveryWebhookDataSendingDomainMember1 value) {
            this.backingStore.set("emailDeliveryWebhookDataSendingDomainMember1", value);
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
     * Composed type wrapper for classes {@link EmailDeliveryWebhookDataStatusCodeMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EmailDeliveryWebhookDataStatusCode implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EmailDeliveryWebhookDataStatusCode} and sets the default values.
         */
        public EmailDeliveryWebhookDataStatusCode() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EmailDeliveryWebhookDataStatusCode}
         */
        @jakarta.annotation.Nonnull
        public static EmailDeliveryWebhookDataStatusCode createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EmailDeliveryWebhookDataStatusCode result = new EmailDeliveryWebhookDataStatusCode();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEmailDeliveryWebhookDataStatusCodeMember1(new EmailDeliveryWebhookDataStatusCodeMember1());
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
         * Gets the EmailDeliveryWebhookData_statusCodeMember1 property value. Composed type representation for type {@link EmailDeliveryWebhookDataStatusCodeMember1}
         * @return a {@link EmailDeliveryWebhookDataStatusCodeMember1}
         */
        @jakarta.annotation.Nullable
        public EmailDeliveryWebhookDataStatusCodeMember1 getEmailDeliveryWebhookDataStatusCodeMember1() {
            return this.backingStore.get("emailDeliveryWebhookDataStatusCodeMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEmailDeliveryWebhookDataStatusCodeMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEmailDeliveryWebhookDataStatusCodeMember1());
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
                writer.writeObjectValue(null, this.getEmailDeliveryWebhookDataStatusCodeMember1());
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
         * Sets the EmailDeliveryWebhookData_statusCodeMember1 property value. Composed type representation for type {@link EmailDeliveryWebhookDataStatusCodeMember1}
         * @param value Value to set for the EmailDeliveryWebhookData_statusCodeMember1 property.
         */
        public void setEmailDeliveryWebhookDataStatusCodeMember1(@jakarta.annotation.Nullable final EmailDeliveryWebhookDataStatusCodeMember1 value) {
            this.backingStore.set("emailDeliveryWebhookDataStatusCodeMember1", value);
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
