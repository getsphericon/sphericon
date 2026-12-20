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
 * One email the Workspace sent or tried to send: the record of a transactional send, which`POST /emails` answers and `GET /messages/{messageId}` reads again. Its `deliveryState` moves as the deliverydoes: `pending`, then `sent`, then `delivered` or `bounced`.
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
     * Gets the channel property value. The delivery channel
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getChannel() {
        return this.backingStore.get("channel");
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
     * Gets the destination property value. The normalized destination address; null once an Erasure anonymized the message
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(11);
        deserializerMap.put("bouncedAt", (n) -> { this.setBouncedAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getStringValue()); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("deliveredAt", (n) -> { this.setDeliveredAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("deliveryState", (n) -> { this.setDeliveryState(n.getEnumValue(MessageDeliveryState::forValue)); });
        deserializerMap.put("destination", (n) -> { this.setDestination(n.getObjectValue(MessageResourceDestination::createFromDiscriminatorValue)); });
        deserializerMap.put("failure", (n) -> { this.setFailure(n.getObjectValue(MessageResourceFailure::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("sentAt", (n) -> { this.setSentAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("skippedReason", (n) -> { this.setSkippedReason(n.getEnumValue(SkippedReason::forValue)); });
        deserializerMap.put("templateId", (n) -> { this.setTemplateId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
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
     * Gets the templateId property value. The Template the send referenced
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getTemplateId() {
        return this.backingStore.get("templateId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("bouncedAt", this.getBouncedAt());
        writer.writeStringValue("channel", this.getChannel());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("deliveredAt", this.getDeliveredAt());
        writer.writeEnumValue("deliveryState", this.getDeliveryState());
        writer.writeObjectValue("destination", this.getDestination());
        writer.writeObjectValue("failure", this.getFailure());
        writer.writeStringValue("id", this.getId());
        writer.writeObjectValue("sentAt", this.getSentAt());
        writer.writeEnumValue("skippedReason", this.getSkippedReason());
        writer.writeObjectValue("templateId", this.getTemplateId());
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
     * Sets the bouncedAt property value. When the provider first reported the message bounced
     * @param value Value to set for the bouncedAt property.
     */
    public void setBouncedAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("bouncedAt", value);
    }
    /**
     * Sets the channel property value. The delivery channel
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("channel", value);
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
     * Sets the destination property value. The normalized destination address; null once an Erasure anonymized the message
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
     * Sets the templateId property value. The Template the send referenced
     * @param value Value to set for the templateId property.
     */
    public void setTemplateId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("templateId", value);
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
}
