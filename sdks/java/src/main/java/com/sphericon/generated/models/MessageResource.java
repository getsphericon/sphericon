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
 * One message the Workspace sent or decided not to send, on any Channel: what asked for it, where itsdelivery is, and why it was skipped or failed. Its `deliveryState` moves as the delivery does:`pending`, then `sent`, then `delivered`, `bounced` or `undelivered`.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class MessageResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link MessageResource} and sets the default values.
     */
    public MessageResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link MessageResource}
     */
    @jakarta.annotation.Nonnull
    public static MessageResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new MessageResource();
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
     * Gets the automationId property value. The Automation that sent the message; null on every other kind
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
     * Gets the bouncedAt property value. When the provider first reported the message bounced
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getBouncedAt() {
        return this.backingStore.get("bouncedAt");
    }
    /**
     * Gets the broadcastId property value. The Broadcast that sent the message; null on every other kind
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getBroadcastId() {
        return this.backingStore.get("broadcastId");
    }
    /**
     * Gets the captured property value. True when a Test inbox took the message: it was captured and reached nobody
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getCaptured() {
        return this.backingStore.get("captured");
    }
    /**
     * Gets the channel property value. The delivery channel
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the clickedAt property value. When the person first clicked a link of the message; a click made by software is not one
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getClickedAt() {
        return this.backingStore.get("clickedAt");
    }
    /**
     * Gets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getComplainedAt() {
        return this.backingStore.get("complainedAt");
    }
    /**
     * Gets the contactId property value. The Contact the message is for; null when its address belongs to no Contact, and once the Contact is erased
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the createdAt property value. When the send was claimed, before the provider was called
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the deliveredAt property value. When the provider first reported the message delivered
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getDeliveredAt() {
        return this.backingStore.get("deliveredAt");
    }
    /**
     * Gets the deliveryState property value. Where the message is in its delivery
     * @return a {@link MessageDeliveryState}
     */
    @jakarta.annotation.Nullable
    public MessageDeliveryState getDeliveryState() {
        return this.backingStore.get("deliveryState");
    }
    /**
     * Gets the destination property value. The normalized destination address; null when the Contact had none, and once an Erasure anonymized the message
     * @return a {@link MessageResourceDestination}
     */
    @jakarta.annotation.Nullable
    public MessageResourceDestination getDestination() {
        return this.backingStore.get("destination");
    }
    /**
     * Gets the failure property value. What a `failed` message failed with, in the provider&apos;s or the renderer&apos;s words; null on every other delivery state
     * @return a {@link MessageResourceFailure}
     */
    @jakarta.annotation.Nullable
    public MessageResourceFailure getFailure() {
        return this.backingStore.get("failure");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(24);
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("bouncedAt", (n) -> { this.setBouncedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("broadcastId", (n) -> { this.setBroadcastId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("captured", (n) -> { this.setCaptured(n.getBooleanValue()); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getStringValue()); });
        deserializerMap.put("clickedAt", (n) -> { this.setClickedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("complainedAt", (n) -> { this.setComplainedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("deliveredAt", (n) -> { this.setDeliveredAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("deliveryState", (n) -> { this.setDeliveryState(n.getEnumValue(MessageDeliveryState::forValue)); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getObjectValue(MessageResourceDestination::createFromDiscriminatorValue)); });
        deserializerMap.put("failure", (n) -> { this.setFailure(n.getObjectValue(MessageResourceFailure::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("kind", (n) -> { this.setKind(n.getEnumValue(MessageKind::forValue)); });
        deserializerMap.put("openedAt", (n) -> { this.setOpenedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("sentAt", (n) -> { this.setSentAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("skippedReason", (n) -> { this.setSkippedReason(n.getEnumValue(SkippedReason::forValue)); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getObjectValue(MessageResourceSubject::createFromDiscriminatorValue)); });
        deserializerMap.put("templateId", (n) -> { this.setTemplateId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("tracked", (n) -> { this.setTracked(n.getBooleanValue()); });
        deserializerMap.put("undeliveredAt", (n) -> { this.setUndeliveredAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("undeliveredCode", (n) -> { this.setUndeliveredCode(n.getObjectValue(MessageResourceUndeliveredCode::createFromDiscriminatorValue)); });
        deserializerMap.put("unsubscribedAt", (n) -> { this.setUnsubscribedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. Unique identifier
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the kind property value. What asked for the message
     * @return a {@link MessageKind}
     */
    @jakarta.annotation.Nullable
    public MessageKind getKind() {
        return this.backingStore.get("kind");
    }
    /**
     * Gets the openedAt property value. When the person first opened the message; an open made by software is not one
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getOpenedAt() {
        return this.backingStore.get("openedAt");
    }
    /**
     * Gets the sentAt property value. When the provider accepted the message
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getSentAt() {
        return this.backingStore.get("sentAt");
    }
    /**
     * Gets the skippedReason property value. Why a `skipped` message was skipped; null on every other delivery state
     * @return a {@link SkippedReason}
     */
    @jakarta.annotation.Nullable
    public SkippedReason getSkippedReason() {
        return this.backingStore.get("skippedReason");
    }
    /**
     * Gets the subject property value. The subject the person received, merge tags filled; null on every Channel but email, for a message that was not sent, and once the Contact is erased
     * @return a {@link MessageResourceSubject}
     */
    @jakarta.annotation.Nullable
    public MessageResourceSubject getSubject() {
        return this.backingStore.get("subject");
    }
    /**
     * Gets the templateId property value. The Template the send referenced
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getTemplateId() {
        return this.backingStore.get("templateId");
    }
    /**
     * Gets the tracked property value. Whether opens and clicks of the message are recorded. False too once its tracking was withdrawn. When false, a null `openedAt` or `clickedAt` says nothing about the person
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getTracked() {
        return this.backingStore.get("tracked");
    }
    /**
     * Gets the undeliveredAt property value. When the provider reported the message undelivered (SMS)
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getUndeliveredAt() {
        return this.backingStore.get("undeliveredAt");
    }
    /**
     * Gets the undeliveredCode property value. The provider&apos;s error code of the undelivered report; null when it gave none
     * @return a {@link MessageResourceUndeliveredCode}
     */
    @jakarta.annotation.Nullable
    public MessageResourceUndeliveredCode getUndeliveredCode() {
        return this.backingStore.get("undeliveredCode");
    }
    /**
     * Gets the unsubscribedAt property value. When the person first opted out by a link in the message
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getUnsubscribedAt() {
        return this.backingStore.get("unsubscribedAt");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("automationId", this.getAutomationId());
        writer.writeObjectValue("bouncedAt", this.getBouncedAt());
        writer.writeObjectValue("broadcastId", this.getBroadcastId());
        writer.writeBooleanValue("captured", this.getCaptured());
        writer.writeStringValue("channel", this.getChannel());
        writer.writeObjectValue("clickedAt", this.getClickedAt());
        writer.writeObjectValue("complainedAt", this.getComplainedAt());
        writer.writeObjectValue("contactId", this.getContactId());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("deliveredAt", this.getDeliveredAt());
        writer.writeEnumValue("deliveryState", this.getDeliveryState());
        writer.writeObjectValue("destination", this.getDestination());
        writer.writeObjectValue("failure", this.getFailure());
        writer.writeStringValue("id", this.getId());
        writer.writeEnumValue("kind", this.getKind());
        writer.writeObjectValue("openedAt", this.getOpenedAt());
        writer.writeObjectValue("sentAt", this.getSentAt());
        writer.writeEnumValue("skippedReason", this.getSkippedReason());
        writer.writeObjectValue("subject", this.getSubject());
        writer.writeObjectValue("templateId", this.getTemplateId());
        writer.writeBooleanValue("tracked", this.getTracked());
        writer.writeObjectValue("undeliveredAt", this.getUndeliveredAt());
        writer.writeObjectValue("undeliveredCode", this.getUndeliveredCode());
        writer.writeObjectValue("unsubscribedAt", this.getUnsubscribedAt());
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
     * Sets the automationId property value. The Automation that sent the message; null on every other kind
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
     * Sets the bouncedAt property value. When the provider first reported the message bounced
     * @param value Value to set for the bouncedAt property.
     */
    public void setBouncedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("bouncedAt", value);
    }
    /**
     * Sets the broadcastId property value. The Broadcast that sent the message; null on every other kind
     * @param value Value to set for the broadcastId property.
     */
    public void setBroadcastId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("broadcastId", value);
    }
    /**
     * Sets the captured property value. True when a Test inbox took the message: it was captured and reached nobody
     * @param value Value to set for the captured property.
     */
    public void setCaptured(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("captured", value);
    }
    /**
     * Sets the channel property value. The delivery channel
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the clickedAt property value. When the person first clicked a link of the message; a click made by software is not one
     * @param value Value to set for the clickedAt property.
     */
    public void setClickedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("clickedAt", value);
    }
    /**
     * Sets the complainedAt property value. When the provider first reported a spam complaint about the message
     * @param value Value to set for the complainedAt property.
     */
    public void setComplainedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("complainedAt", value);
    }
    /**
     * Sets the contactId property value. The Contact the message is for; null when its address belongs to no Contact, and once the Contact is erased
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the createdAt property value. When the send was claimed, before the provider was called
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the deliveredAt property value. When the provider first reported the message delivered
     * @param value Value to set for the deliveredAt property.
     */
    public void setDeliveredAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("deliveredAt", value);
    }
    /**
     * Sets the deliveryState property value. Where the message is in its delivery
     * @param value Value to set for the deliveryState property.
     */
    public void setDeliveryState(@jakarta.annotation.Nullable final MessageDeliveryState value) {
        this.backingStore.set("deliveryState", value);
    }
    /**
     * Sets the destination property value. The normalized destination address; null when the Contact had none, and once an Erasure anonymized the message
     * @param value Value to set for the destination property.
     */
    public void setDestination(@jakarta.annotation.Nullable final MessageResourceDestination value) {
        this.backingStore.set("destination", value);
    }
    /**
     * Sets the failure property value. What a `failed` message failed with, in the provider&apos;s or the renderer&apos;s words; null on every other delivery state
     * @param value Value to set for the failure property.
     */
    public void setFailure(@jakarta.annotation.Nullable final MessageResourceFailure value) {
        this.backingStore.set("failure", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the kind property value. What asked for the message
     * @param value Value to set for the kind property.
     */
    public void setKind(@jakarta.annotation.Nullable final MessageKind value) {
        this.backingStore.set("kind", value);
    }
    /**
     * Sets the openedAt property value. When the person first opened the message; an open made by software is not one
     * @param value Value to set for the openedAt property.
     */
    public void setOpenedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("openedAt", value);
    }
    /**
     * Sets the sentAt property value. When the provider accepted the message
     * @param value Value to set for the sentAt property.
     */
    public void setSentAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("sentAt", value);
    }
    /**
     * Sets the skippedReason property value. Why a `skipped` message was skipped; null on every other delivery state
     * @param value Value to set for the skippedReason property.
     */
    public void setSkippedReason(@jakarta.annotation.Nullable final SkippedReason value) {
        this.backingStore.set("skippedReason", value);
    }
    /**
     * Sets the subject property value. The subject the person received, merge tags filled; null on every Channel but email, for a message that was not sent, and once the Contact is erased
     * @param value Value to set for the subject property.
     */
    public void setSubject(@jakarta.annotation.Nullable final MessageResourceSubject value) {
        this.backingStore.set("subject", value);
    }
    /**
     * Sets the templateId property value. The Template the send referenced
     * @param value Value to set for the templateId property.
     */
    public void setTemplateId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("templateId", value);
    }
    /**
     * Sets the tracked property value. Whether opens and clicks of the message are recorded. False too once its tracking was withdrawn. When false, a null `openedAt` or `clickedAt` says nothing about the person
     * @param value Value to set for the tracked property.
     */
    public void setTracked(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("tracked", value);
    }
    /**
     * Sets the undeliveredAt property value. When the provider reported the message undelivered (SMS)
     * @param value Value to set for the undeliveredAt property.
     */
    public void setUndeliveredAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("undeliveredAt", value);
    }
    /**
     * Sets the undeliveredCode property value. The provider&apos;s error code of the undelivered report; null when it gave none
     * @param value Value to set for the undeliveredCode property.
     */
    public void setUndeliveredCode(@jakarta.annotation.Nullable final MessageResourceUndeliveredCode value) {
        this.backingStore.set("undeliveredCode", value);
    }
    /**
     * Sets the unsubscribedAt property value. When the person first opted out by a link in the message
     * @param value Value to set for the unsubscribedAt property.
     */
    public void setUnsubscribedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("unsubscribedAt", value);
    }
    /**
     * Composed type wrapper for classes {@link MessageResourceDestinationMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageResourceDestination implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageResourceDestination} and sets the default values.
         */
        public MessageResourceDestination() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageResourceDestination}
         */
        @jakarta.annotation.Nonnull
        public static MessageResourceDestination createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageResourceDestination result = new MessageResourceDestination();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageResourceDestinationMember1(new MessageResourceDestinationMember1());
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
            if (this.getMessageResourceDestinationMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageResourceDestinationMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageResource_destinationMember1 property value. Composed type representation for type {@link MessageResourceDestinationMember1}
         * @return a {@link MessageResourceDestinationMember1}
         */
        @jakarta.annotation.Nullable
        public MessageResourceDestinationMember1 getMessageResourceDestinationMember1() {
            return this.backingStore.get("messageResourceDestinationMember1");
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
                writer.writeObjectValue(null, this.getMessageResourceDestinationMember1());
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
         * Sets the MessageResource_destinationMember1 property value. Composed type representation for type {@link MessageResourceDestinationMember1}
         * @param value Value to set for the MessageResource_destinationMember1 property.
         */
        public void setMessageResourceDestinationMember1(@jakarta.annotation.Nullable final MessageResourceDestinationMember1 value) {
            this.backingStore.set("messageResourceDestinationMember1", value);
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
     * Composed type wrapper for classes {@link MessageResourceFailureMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageResourceFailure implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageResourceFailure} and sets the default values.
         */
        public MessageResourceFailure() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageResourceFailure}
         */
        @jakarta.annotation.Nonnull
        public static MessageResourceFailure createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageResourceFailure result = new MessageResourceFailure();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageResourceFailureMember1(new MessageResourceFailureMember1());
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
            if (this.getMessageResourceFailureMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageResourceFailureMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageResource_failureMember1 property value. Composed type representation for type {@link MessageResourceFailureMember1}
         * @return a {@link MessageResourceFailureMember1}
         */
        @jakarta.annotation.Nullable
        public MessageResourceFailureMember1 getMessageResourceFailureMember1() {
            return this.backingStore.get("messageResourceFailureMember1");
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
                writer.writeObjectValue(null, this.getMessageResourceFailureMember1());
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
         * Sets the MessageResource_failureMember1 property value. Composed type representation for type {@link MessageResourceFailureMember1}
         * @param value Value to set for the MessageResource_failureMember1 property.
         */
        public void setMessageResourceFailureMember1(@jakarta.annotation.Nullable final MessageResourceFailureMember1 value) {
            this.backingStore.set("messageResourceFailureMember1", value);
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
     * Composed type wrapper for classes {@link MessageResourceSubjectMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageResourceSubject implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageResourceSubject} and sets the default values.
         */
        public MessageResourceSubject() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageResourceSubject}
         */
        @jakarta.annotation.Nonnull
        public static MessageResourceSubject createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageResourceSubject result = new MessageResourceSubject();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageResourceSubjectMember1(new MessageResourceSubjectMember1());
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
            if (this.getMessageResourceSubjectMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageResourceSubjectMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageResource_subjectMember1 property value. Composed type representation for type {@link MessageResourceSubjectMember1}
         * @return a {@link MessageResourceSubjectMember1}
         */
        @jakarta.annotation.Nullable
        public MessageResourceSubjectMember1 getMessageResourceSubjectMember1() {
            return this.backingStore.get("messageResourceSubjectMember1");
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
                writer.writeObjectValue(null, this.getMessageResourceSubjectMember1());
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
         * Sets the MessageResource_subjectMember1 property value. Composed type representation for type {@link MessageResourceSubjectMember1}
         * @param value Value to set for the MessageResource_subjectMember1 property.
         */
        public void setMessageResourceSubjectMember1(@jakarta.annotation.Nullable final MessageResourceSubjectMember1 value) {
            this.backingStore.set("messageResourceSubjectMember1", value);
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
     * Composed type wrapper for classes {@link MessageResourceUndeliveredCodeMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class MessageResourceUndeliveredCode implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link MessageResourceUndeliveredCode} and sets the default values.
         */
        public MessageResourceUndeliveredCode() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link MessageResourceUndeliveredCode}
         */
        @jakarta.annotation.Nonnull
        public static MessageResourceUndeliveredCode createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final MessageResourceUndeliveredCode result = new MessageResourceUndeliveredCode();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setMessageResourceUndeliveredCodeMember1(new MessageResourceUndeliveredCodeMember1());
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
            if (this.getMessageResourceUndeliveredCodeMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getMessageResourceUndeliveredCodeMember1());
            }
            return new HashMap<String, java.util.function.Consumer<ParseNode>>();
        }
        /**
         * Gets the MessageResource_undeliveredCodeMember1 property value. Composed type representation for type {@link MessageResourceUndeliveredCodeMember1}
         * @return a {@link MessageResourceUndeliveredCodeMember1}
         */
        @jakarta.annotation.Nullable
        public MessageResourceUndeliveredCodeMember1 getMessageResourceUndeliveredCodeMember1() {
            return this.backingStore.get("messageResourceUndeliveredCodeMember1");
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
                writer.writeObjectValue(null, this.getMessageResourceUndeliveredCodeMember1());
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
         * Sets the MessageResource_undeliveredCodeMember1 property value. Composed type representation for type {@link MessageResourceUndeliveredCodeMember1}
         * @param value Value to set for the MessageResource_undeliveredCodeMember1 property.
         */
        public void setMessageResourceUndeliveredCodeMember1(@jakarta.annotation.Nullable final MessageResourceUndeliveredCodeMember1 value) {
            this.backingStore.set("messageResourceUndeliveredCodeMember1", value);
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
