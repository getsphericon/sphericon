package com.sphericon.generated.models;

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
 * Event payload
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class EventInput implements BackedModel, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link EventInput} and sets the default values.
     */
    public EventInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link EventInput}
     */
    @jakarta.annotation.Nonnull
    public static EventInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        return new EventInput();
    }
    /**
     * Gets the action property value. Customer Event action. System events and Instance activity actions are reserved.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getAction() {
        return this.backingStore.get("action");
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
     * Gets the clientEventId property value. Generate one ID per Event and reuse it on retries to this intake in the same Workspace.A repeat of an Order Completed also matches by originating system, store and order_id. An Order Refunded with arefund_id also matches that refund within its order, even without a clientEventId. An order is cancelledonce: a further Order Cancelled of it is a repeat, whatever its time. A repeatedfinancial identity must agree on the Order, action, amount, currency, any refund_id and,when both send a products list, the products (a repeat without products agrees with any).An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.Conflicting financial input is refused. Other Events without an ID are recorded individually.
     * @return a {@link ClientEventId}
     */
    @jakarta.annotation.Nullable
    public ClientEventId getClientEventId() {
        return this.backingStore.get("clientEventId");
    }
    /**
     * Gets the email property value. Email address associated with the event
     * @return a {@link EmailAddress}
     */
    @jakarta.annotation.Nullable
    public EmailAddress getEmail() {
        return this.backingStore.get("email");
    }
    /**
     * The deserialization information for the current model
     * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
     */
    @jakarta.annotation.Nonnull
    public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("action", (n) -> { this.setAction(n.getStringValue()); });
        deserializerMap.put("clientEventId", (n) -> { this.setClientEventId(n.getObjectValue(ClientEventId::createFromDiscriminatorValue)); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getObjectValue(EmailAddress::createFromDiscriminatorValue)); });
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getObjectValue(Timestamp::createFromDiscriminatorValue)); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getObjectValue(EventInputPhone::createFromDiscriminatorValue)); });
        deserializerMap.put("properties", (n) -> { this.setProperties(n.getObjectValue(JsonObject::createFromDiscriminatorValue)); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the occurredAt property value. Event occurrence timestamp
     * @return a {@link Timestamp}
     */
    @jakarta.annotation.Nullable
    public Timestamp getOccurredAt() {
        return this.backingStore.get("occurredAt");
    }
    /**
     * Gets the phone property value. Phone number associated with the event
     * @return a {@link EventInputPhone}
     */
    @jakarta.annotation.Nullable
    public EventInputPhone getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the properties property value. Event properties. Supply both `order_system` and `order_store` as stable external textidentifiers on order events when the Workspace receives orders from several stores.Forwarded copies of the same order must use the same identifiers. The Workspace&apos;sauthoritative feed, when set for that origin, determines which copies are recorded.
     * @return a {@link JsonObject}
     */
    @jakarta.annotation.Nullable
    public JsonObject getProperties() {
        return this.backingStore.get("properties");
    }
    /**
     * Gets the subjectId property value. Canonical subject identifier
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
        writer.writeObjectValue("clientEventId", this.getClientEventId());
        writer.writeObjectValue("email", this.getEmail());
        writer.writeObjectValue("occurredAt", this.getOccurredAt());
        writer.writeObjectValue("phone", this.getPhone());
        writer.writeObjectValue("properties", this.getProperties());
        writer.writeStringValue("subjectId", this.getSubjectId());
    }
    /**
     * Sets the action property value. Customer Event action. System events and Instance activity actions are reserved.
     * @param value Value to set for the action property.
     */
    public void setAction(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("action", value);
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
     * Sets the clientEventId property value. Generate one ID per Event and reuse it on retries to this intake in the same Workspace.A repeat of an Order Completed also matches by originating system, store and order_id. An Order Refunded with arefund_id also matches that refund within its order, even without a clientEventId. An order is cancelledonce: a further Order Cancelled of it is a repeat, whatever its time. A repeatedfinancial identity must agree on the Order, action, amount, currency, any refund_id and,when both send a products list, the products (a repeat without products agrees with any).An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.Conflicting financial input is refused. Other Events without an ID are recorded individually.
     * @param value Value to set for the clientEventId property.
     */
    public void setClientEventId(@jakarta.annotation.Nullable final ClientEventId value) {
        this.backingStore.set("clientEventId", value);
    }
    /**
     * Sets the email property value. Email address associated with the event
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final EmailAddress value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the occurredAt property value. Event occurrence timestamp
     * @param value Value to set for the occurredAt property.
     */
    public void setOccurredAt(@jakarta.annotation.Nullable final Timestamp value) {
        this.backingStore.set("occurredAt", value);
    }
    /**
     * Sets the phone property value. Phone number associated with the event
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final EventInputPhone value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the properties property value. Event properties. Supply both `order_system` and `order_store` as stable external textidentifiers on order events when the Workspace receives orders from several stores.Forwarded copies of the same order must use the same identifiers. The Workspace&apos;sauthoritative feed, when set for that origin, determines which copies are recorded.
     * @param value Value to set for the properties property.
     */
    public void setProperties(@jakarta.annotation.Nullable final JsonObject value) {
        this.backingStore.set("properties", value);
    }
    /**
     * Sets the subjectId property value. Canonical subject identifier
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subjectId", value);
    }
    /**
     * Composed type wrapper for classes {@link EventInputPhoneMember1}, {@link String}
     */
    @jakarta.annotation.Generated("com.microsoft.kiota")
    public static class EventInputPhone implements BackedModel, ComposedTypeWrapper, Parsable {
        /**
         * Stores model information.
         */
        @jakarta.annotation.Nonnull
        protected BackingStore backingStore;
        /**
         * Instantiates a new {@link EventInputPhone} and sets the default values.
         */
        public EventInputPhone() {
            this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
        }
        /**
         * Creates a new instance of the appropriate class based on discriminator value
         * @param parseNode The parse node to use to read the discriminator value and create the object
         * @return a {@link EventInputPhone}
         */
        @jakarta.annotation.Nonnull
        public static EventInputPhone createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
            Objects.requireNonNull(parseNode);
            final EventInputPhone result = new EventInputPhone();
            if (parseNode.getStringValue() != null) {
                result.setString(parseNode.getStringValue());
            } else {
                result.setEventInputPhoneMember1(new EventInputPhoneMember1());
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
         * Gets the EventInput_phoneMember1 property value. Composed type representation for type {@link EventInputPhoneMember1}
         * @return a {@link EventInputPhoneMember1}
         */
        @jakarta.annotation.Nullable
        public EventInputPhoneMember1 getEventInputPhoneMember1() {
            return this.backingStore.get("eventInputPhoneMember1");
        }
        /**
         * The deserialization information for the current model
         * @return a {@link Map<String, java.util.function.Consumer<ParseNode>>}
         */
        @jakarta.annotation.Nonnull
        public Map<String, java.util.function.Consumer<ParseNode>> getFieldDeserializers() {
            if (this.getEventInputPhoneMember1() != null) {
                return ParseNodeHelper.mergeDeserializersForIntersectionWrapper(this.getEventInputPhoneMember1());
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
                writer.writeObjectValue(null, this.getEventInputPhoneMember1());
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
         * Sets the EventInput_phoneMember1 property value. Composed type representation for type {@link EventInputPhoneMember1}
         * @param value Value to set for the EventInput_phoneMember1 property.
         */
        public void setEventInputPhoneMember1(@jakarta.annotation.Nullable final EventInputPhoneMember1 value) {
            this.backingStore.set("eventInputPhoneMember1", value);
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
