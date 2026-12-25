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
 * One Event of the Event log: what happened, to whom and when. What happened never changes. An anonymous Event is linked to its Contact once the person is identified, and an Erasure of the Contact deletes the Event or, for most System events, keeps it without the Contact, the addresses, the references and the personal properties. A Connection records a store&apos;s order as the order Events too: `Order Completed`, `Order Updated` for a change of the purchase, `Order Refunded` for each refund and `Order Cancelled`.
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventResource implements AdditionalDataHolder, BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventResource} and sets the default values.
     */
    public EventResource() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        this.setAdditionalData(new HashMap<>());
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventResource}
     */
    @jakarta.annotation.Nonnull
    public static EventResource createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EventResource();
    }
    /**
     * Gets the action property value. Event action: a System event (`SystemEventAction`), an Instance activity Event (`InstanceActivityAction`), or the customer&apos;s own
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAction() {
        return this.backingStore.get("action");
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
     * Gets the automationId property value. The Automation the Event is about: an Enrollment&apos;s, or the one whose message it is about; null on every other Event, and once the Contact is erased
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
     * Gets the broadcastId property value. The Broadcast whose message the Event is about; null on every other Event, and once the Contact is erased
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getBroadcastId() {
        return this.backingStore.get("broadcastId");
    }
    /**
     * Gets the channel property value. The Channel of a System event; null on every other Event, on a System event about no Channel, and on one whose Channel an Erasure cleared
     * @return a {@link ChannelStateChannel}
     */
    @jakarta.annotation.Nullable
    public ChannelStateChannel getChannel() {
        return this.backingStore.get("channel");
    }
    /**
     * Gets the contactId property value. The Contact the Event is linked to; null for an anonymous Event, and once the Contact is erased
     * @return a {@link EntityId}
     */
    @jakarta.annotation.Nullable
    public EntityId getContactId() {
        return this.backingStore.get("contactId");
    }
    /**
     * Gets the createdAt property value. When the Event was recorded
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getCreatedAt() {
        return this.backingStore.get("createdAt");
    }
    /**
     * Gets the email property value. The email address the Event arrived with; null when it had none, and once the Contact is erased
     * @return a {@link EventResourceEmail}
     */
    @jakarta.annotation.Nullable
    public EventResourceEmail getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(13);
        deserializerMap.put("action", (n) -> { this.setAction(n.getStringValue()); });
        deserializerMap.put("automationId", (n) -> { this.setAutomationId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("broadcastId", (n) -> { this.setBroadcastId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("channel", (n) -> { this.setChannel(n.getEnumValue(ChannelStateChannel::forValue)); });
        deserializerMap.put("contactId", (n) -> { this.setContactId(n.getObjectValue(EntityId::createFromDiscriminatorValue)); });
        deserializerMap.put("createdAt", (n) -> { this.setCreatedAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(EventResourceEmail::createFromDiscriminatorValue)); });
        deserializerMap.put("id", (n) -> { this.setId(n.getStringValue()); });
        deserializerMap.put("machine", (n) -> { this.setMachine(n.getBooleanValue()); });
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getOffsetDateTimeValue()); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getObjectValue(EventResourcePhone::createFromDiscriminatorValue)); });
        deserializerMap.put("properties", (n) -> { this.setProperties(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getStringValue()); });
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
     * Gets the machine property value. Whether the open or click was made by software, such as a link scanner, and not by the person. False on every other Event
     * @return a {@link Boolean}
     */
    @jakarta.annotation.Nullable
    public Boolean getMachine() {
        return this.backingStore.get("machine");
    }
    /**
     * Gets the occurredAt property value. When the Event happened: the time the source gave, or when it was published if it gave none
     * @return a {@link OffsetDateTime}
     */
    @jakarta.annotation.Nullable
    public OffsetDateTime getOccurredAt() {
        return this.backingStore.get("occurredAt");
    }
    /**
     * Gets the phone property value. The phone number the Event arrived with, as it was sent; null when it had none, and once the Contact is erased
     * @return a {@link EventResourcePhone}
     */
    @jakarta.annotation.Nullable
    public EventResourcePhone getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the properties property value. The Event&apos;s properties; null when it has none. A number of more than 15 digits is rounded
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getProperties() {
        return this.backingStore.get("properties");
    }
    /**
     * Gets the subjectId property value. The subject identifier the Event arrived with; empty when it had none, and once the Contact is erased
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getSubjectId() {
        return this.backingStore.get("subjectId");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        writer.writeStringValue("action", this.getAction());
        writer.writeObjectValue("automationId", this.getAutomationId());
        writer.writeObjectValue("broadcastId", this.getBroadcastId());
        writer.writeEnumValue("channel", this.getChannel());
        writer.writeObjectValue("contactId", this.getContactId());
        writer.writeOffsetDateTimeValue("createdAt", this.getCreatedAt());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeStringValue("id", this.getId());
        writer.writeBooleanValue("machine", this.getMachine());
        writer.writeOffsetDateTimeValue("occurredAt", this.getOccurredAt());
        writer.writeObjectValue("phone", this.getPhone());
        writer.writeObjectValue("properties", this.getProperties());
        writer.writeStringValue("subjectId", this.getSubjectId());
        writer.writeAdditionalData(this.getAdditionalData());
    }
    /**
     * Sets the action property value. Event action: a System event (`SystemEventAction`), an Instance activity Event (`InstanceActivityAction`), or the customer&apos;s own
     * @param value Value to set for the action property.
     */
    public void setAction(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("action", value);
    }
    /**
     * Sets the AdditionalData property value. Stores additional data not described in the OpenAPI description found when deserializing. Can be used for serialization as well.
     * @param value Value to set for the AdditionalData property.
     */
    public void setAdditionalData(@jakarta.annotation.Nullable final Map<String, Object> value) {
        this.backingStore.set("additionalData", value);
    }
    /**
     * Sets the automationId property value. The Automation the Event is about: an Enrollment&apos;s, or the one whose message it is about; null on every other Event, and once the Contact is erased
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
     * Sets the broadcastId property value. The Broadcast whose message the Event is about; null on every other Event, and once the Contact is erased
     * @param value Value to set for the broadcastId property.
     */
    public void setBroadcastId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("broadcastId", value);
    }
    /**
     * Sets the channel property value. The Channel of a System event; null on every other Event, on a System event about no Channel, and on one whose Channel an Erasure cleared
     * @param value Value to set for the channel property.
     */
    public void setChannel(@jakarta.annotation.Nullable final ChannelStateChannel value) {
        this.backingStore.set("channel", value);
    }
    /**
     * Sets the contactId property value. The Contact the Event is linked to; null for an anonymous Event, and once the Contact is erased
     * @param value Value to set for the contactId property.
     */
    public void setContactId(@jakarta.annotation.Nullable final EntityId value) {
        this.backingStore.set("contactId", value);
    }
    /**
     * Sets the createdAt property value. When the Event was recorded
     * @param value Value to set for the createdAt property.
     */
    public void setCreatedAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("createdAt", value);
    }
    /**
     * Sets the email property value. The email address the Event arrived with; null when it had none, and once the Contact is erased
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final EventResourceEmail value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the id property value. Unique identifier
     * @param value Value to set for the id property.
     */
    public void setId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("id", value);
    }
    /**
     * Sets the machine property value. Whether the open or click was made by software, such as a link scanner, and not by the person. False on every other Event
     * @param value Value to set for the machine property.
     */
    public void setMachine(@jakarta.annotation.Nullable final Boolean value) {
        this.backingStore.set("machine", value);
    }
    /**
     * Sets the occurredAt property value. When the Event happened: the time the source gave, or when it was published if it gave none
     * @param value Value to set for the occurredAt property.
     */
    public void setOccurredAt(@jakarta.annotation.Nullable final OffsetDateTime value) {
        this.backingStore.set("occurredAt", value);
    }
    /**
     * Sets the phone property value. The phone number the Event arrived with, as it was sent; null when it had none, and once the Contact is erased
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final EventResourcePhone value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the properties property value. The Event&apos;s properties; null when it has none. A number of more than 15 digits is rounded
     * @param value Value to set for the properties property.
     */
    public void setProperties(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("properties", value);
    }
    /**
     * Sets the subjectId property value. The subject identifier the Event arrived with; empty when it had none, and once the Contact is erased
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subjectId", value);
    }
    /**
     * Composed type wrapper for classes {@link EventResourceEmailMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EventResourceEmail implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EventResourceEmail} and sets the default values.
         */
        public EventResourceEmail() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EventResourceEmail}
         */
        @jakarta.annotation.Nonnull
        public static EventResourceEmail createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EventResourceEmail result = new EventResourceEmail();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEventResourceEmailMember1(new EventResourceEmailMember1());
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
         * Gets the EventResource_emailMember1 property value. Composed type representation for type {@link EventResourceEmailMember1}
         * @return a {@link EventResourceEmailMember1}
         */
        @jakarta.annotation.Nullable
        public EventResourceEmailMember1 getEventResourceEmailMember1() {
            return this.backingStore.get("eventResourceEmailMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEventResourceEmailMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEventResourceEmailMember1());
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
                writer.writeObjectValue(null, this.getEventResourceEmailMember1());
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
         * Sets the EventResource_emailMember1 property value. Composed type representation for type {@link EventResourceEmailMember1}
         * @param value Value to set for the EventResource_emailMember1 property.
         */
        public void setEventResourceEmailMember1(@jakarta.annotation.Nullable final EventResourceEmailMember1 value) {
            this.backingStore.set("eventResourceEmailMember1", value);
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
     * Composed type wrapper for classes {@link EventResourcePhoneMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EventResourcePhone implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EventResourcePhone} and sets the default values.
         */
        public EventResourcePhone() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EventResourcePhone}
         */
        @jakarta.annotation.Nonnull
        public static EventResourcePhone createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EventResourcePhone result = new EventResourcePhone();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEventResourcePhoneMember1(new EventResourcePhoneMember1());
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
         * Gets the EventResource_phoneMember1 property value. Composed type representation for type {@link EventResourcePhoneMember1}
         * @return a {@link EventResourcePhoneMember1}
         */
        @jakarta.annotation.Nullable
        public EventResourcePhoneMember1 getEventResourcePhoneMember1() {
            return this.backingStore.get("eventResourcePhoneMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEventResourcePhoneMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEventResourcePhoneMember1());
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
                writer.writeObjectValue(null, this.getEventResourcePhoneMember1());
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
         * Sets the EventResource_phoneMember1 property value. Composed type representation for type {@link EventResourcePhoneMember1}
         * @param value Value to set for the EventResource_phoneMember1 property.
         */
        public void setEventResourcePhoneMember1(@jakarta.annotation.Nullable final EventResourcePhoneMember1 value) {
            this.backingStore.set("eventResourcePhoneMember1", value);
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
