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
 * One delivery to a Webhook endpoint, of the event type `Type` with its `Data`. The body is signed by the Standard Webhooks scheme (`webhook-id`, `webhook-timestamp`, `webhook-signature`); route a delivery by its `type`.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class TelegramEngagementTrackingGrantedWebhookEvent implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link TelegramEngagementTrackingGrantedWebhookEvent} and sets the default values.
     */
    public TelegramEngagementTrackingGrantedWebhookEvent() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link TelegramEngagementTrackingGrantedWebhookEvent}
     */
    @jakarta.annotation.Nonnull
    public static TelegramEngagementTrackingGrantedWebhookEvent createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new TelegramEngagementTrackingGrantedWebhookEvent();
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
     * Gets the contactId property value. The Contact the event is about; null for an anonymous Event and for an event about no Contact
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the data property value. What happened, shaped by `type`
     * @return a {@link EngagementTrackingWebhookData}
     */
    @jakarta.annotation.Nullable
    public EngagementTrackingWebhookData getData() {
        return this.backingStore.get("data");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("data", (n) -> { this.setData(n.getObjectValue(EngagementTrackingWebhookData::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("subject", (n) -> { this.setSubject(n.getObjectValue(TelegramEngagementTrackingGrantedWebhookEventSubject::createFromDiscriminatorValue)); });
        deserializerMap.put("type", (n) -> { this.setType(n.getEnumValue(TelegramEngagementTrackingGrantedWebhookEventType::forValue)); });
        deserializerMap.put("workspaceId", (n) -> { this.setWorkspaceId(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the id property value. The delivery&apos;s id, the same on every retry of it: a receiver drops a repeat by it. It is the `webhook-id` header too.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getId() {
        return this.backingStore.get("id");
    }
    /**
     * Gets the occurredAt property value. When the event happened
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getOccurredAt() {
        return this.backingStore.get("occurredAt");
    }
    /**
     * Gets the subject property value. The subject the Event names (an email address or the customer&apos;s subject id); null for an anonymous Event and for an event that is no Event (an Audit entry, a Needs attention change)
     * @return a {@link TelegramEngagementTrackingGrantedWebhookEventSubject}
     */
    @jakarta.annotation.Nullable
    public TelegramEngagementTrackingGrantedWebhookEventSubject getSubject() {
        return this.backingStore.get("subject");
    }
    /**
     * Gets the type property value. The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
     * @return a {@link TelegramEngagementTrackingGrantedWebhookEventType}
     */
    @jakarta.annotation.Nullable
    public TelegramEngagementTrackingGrantedWebhookEventType getType() {
        return this.backingStore.get("type");
    }
    /**
     * Gets the workspaceId property value. The Workspace the event belongs to
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getWorkspaceId() {
        return this.backingStore.get("workspaceId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeObjectValue("contactId", this.getContactId());
        writer.writeObjectValue("data", this.getData());
        writer.writeStringValue("id", this.getId());
        writer.writeOffsetDateTimeValue("occurredAt", this.getOccurredAt());
        writer.writeObjectValue("subject", this.getSubject());
        writer.writeEnumValue("type", this.getType());
        writer.writeStringValue("workspaceId", this.getWorkspaceId());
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
     * Sets the contactId property value. The Contact the event is about; null for an anonymous Event and for an event about no Contact
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the data property value. What happened, shaped by `type`
     * @param value Value to set for the data property.
     */
    public void setData(@jakarta.annotation.Nullable final EngagementTrackingWebhookData value) {
        this.backingStore.set("data", value);
    }
    /**
     * Sets the id property value. The delivery&apos;s id, the same on every retry of it: a receiver drops a repeat by it. It is the `webhook-id` header too.
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the occurredAt property value. When the event happened
     * @param value Value to set for the occurredAt property.
     */
    public void setOccurredAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("occurredAt", value);
    }
    /**
     * Sets the subject property value. The subject the Event names (an email address or the customer&apos;s subject id); null for an anonymous Event and for an event that is no Event (an Audit entry, a Needs attention change)
     * @param value Value to set for the subject property.
     */
    public void setSubject(@jakarta.annotation.Nullable final TelegramEngagementTrackingGrantedWebhookEventSubject value) {
        this.backingStore.set("subject", value);
    }
    /**
     * Sets the type property value. The event type: a System event&apos;s action, an operational subscription, or a customer&apos;s own action
     * @param value Value to set for the type property.
     */
    public void setType(@jakarta.annotation.Nullable final TelegramEngagementTrackingGrantedWebhookEventType value) {
        this.backingStore.set("type", value);
    }
    /**
     * Sets the workspaceId property value. The Workspace the event belongs to
     * @param value Value to set for the workspaceId property.
     */
    public void setWorkspaceId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("workspaceId", value);
    }
    /**
     * Composed type wrapper for classes {@link String}, {@link TelegramEngagementTrackingGrantedWebhookEventSubjectMember1}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class TelegramEngagementTrackingGrantedWebhookEventSubject implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link TelegramEngagementTrackingGrantedWebhookEventSubject} and sets the default values.
         */
        public TelegramEngagementTrackingGrantedWebhookEventSubject() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link TelegramEngagementTrackingGrantedWebhookEventSubject}
         */
        @jakarta.annotation.Nonnull
        public static TelegramEngagementTrackingGrantedWebhookEventSubject createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final TelegramEngagementTrackingGrantedWebhookEventSubject result = new TelegramEngagementTrackingGrantedWebhookEventSubject();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setTelegramEngagementTrackingGrantedWebhookEventSubjectMember1(new TelegramEngagementTrackingGrantedWebhookEventSubjectMember1());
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
            if (this.getTelegramEngagementTrackingGrantedWebhookEventSubjectMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getTelegramEngagementTrackingGrantedWebhookEventSubjectMember1());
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
         * Gets the TelegramEngagementTrackingGrantedWebhookEvent_subjectMember1 property value. Composed type representation for type {@link TelegramEngagementTrackingGrantedWebhookEventSubjectMember1}
         * @return a {@link TelegramEngagementTrackingGrantedWebhookEventSubjectMember1}
         */
        @jakarta.annotation.Nullable
        public TelegramEngagementTrackingGrantedWebhookEventSubjectMember1 getTelegramEngagementTrackingGrantedWebhookEventSubjectMember1() {
            return this.backingStore.get("telegramEngagementTrackingGrantedWebhookEventSubjectMember1");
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
                writer.writeObjectValue(null, this.getTelegramEngagementTrackingGrantedWebhookEventSubjectMember1());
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
         * Sets the string property value. Composed type representation for type {@link String}
         * @param value Value to set for the string property.
         */
        public void setString(@jakarta.annotation.Nullable final String value) {
            this.backingStore.set("string", value);
        }
        /**
         * Sets the TelegramEngagementTrackingGrantedWebhookEvent_subjectMember1 property value. Composed type representation for type {@link TelegramEngagementTrackingGrantedWebhookEventSubjectMember1}
         * @param value Value to set for the TelegramEngagementTrackingGrantedWebhookEvent_subjectMember1 property.
         */
        public void setTelegramEngagementTrackingGrantedWebhookEventSubjectMember1(@jakarta.annotation.Nullable final TelegramEngagementTrackingGrantedWebhookEventSubjectMember1 value) {
            this.backingStore.set("telegramEngagementTrackingGrantedWebhookEventSubjectMember1", value);
        }
    }
}
