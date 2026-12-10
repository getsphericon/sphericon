package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.Parsable;
import com.microsoft.kiota.serialization.ParseNode;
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
     * Gets the clientEventId property value. Generate one ID per Event and reuse it on retries to this intake in the same Workspace.A repeat of an Order Completed also matches by order_id, and an Order Refunded with arefund_id matches by order_id and refund_id, even without a clientEventId. A repeatedfinancial identity must agree on the Order, action, amount, currency and any refund_id.An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.Conflicting financial input is refused. Other Events without an ID are recorded individually.
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getClientEventId() {
        return this.backingStore.get("clientEventId");
    }
    /**
     * Gets the email property value. Email address associated with the event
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
        final HashMap<String, java.util.function.Consumer<ParseNode>> deserializerMap = new HashMap<String, java.util.function.Consumer<ParseNode>>(7);
        deserializerMap.put("action", (n) -> { this.setAction(n.getStringValue()); });
        deserializerMap.put("clientEventId", (n) -> { this.setClientEventId(n.getStringValue()); });
        deserializerMap.put("email", (n) -> { this.setEmail(n.getStringValue()); });
        deserializerMap.put("occurredAt", (n) -> { this.setOccurredAt(n.getStringValue()); });
        deserializerMap.put("phone", (n) -> { this.setPhone(n.getStringValue()); });
        deserializerMap.put("properties", (n) -> { this.setProperties(n.getObjectValue(EventInputProperties::createFromDiscriminatorValue)); });
        deserializerMap.put("subjectId", (n) -> { this.setSubjectId(n.getStringValue()); });
        return deserializerMap;
    }
    /**
     * Gets the occurredAt property value. Event occurrence timestamp
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getOccurredAt() {
        return this.backingStore.get("occurredAt");
    }
    /**
     * Gets the phone property value. Phone number associated with the event
     * @return a {@link String}
     */
    @jakarta.annotation.Nullable
    public String getPhone() {
        return this.backingStore.get("phone");
    }
    /**
     * Gets the properties property value. Event properties
     * @return a {@link EventInputProperties}
     */
    @jakarta.annotation.Nullable
    public EventInputProperties getProperties() {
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
        writer.writeStringValue("clientEventId", this.getClientEventId());
        writer.writeStringValue("email", this.getEmail());
        writer.writeStringValue("occurredAt", this.getOccurredAt());
        writer.writeStringValue("phone", this.getPhone());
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
     * Sets the clientEventId property value. Generate one ID per Event and reuse it on retries to this intake in the same Workspace.A repeat of an Order Completed also matches by order_id, and an Order Refunded with arefund_id matches by order_id and refund_id, even without a clientEventId. A repeatedfinancial identity must agree on the Order, action, amount, currency and any refund_id.An explicit occurredAt must match the accepted time. Omitting it on a retry reuses that time.Conflicting financial input is refused. Other Events without an ID are recorded individually.
     * @param value Value to set for the clientEventId property.
     */
    public void setClientEventId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("clientEventId", value);
    }
    /**
     * Sets the email property value. Email address associated with the event
     * @param value Value to set for the email property.
     */
    public void setEmail(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("email", value);
    }
    /**
     * Sets the occurredAt property value. Event occurrence timestamp
     * @param value Value to set for the occurredAt property.
     */
    public void setOccurredAt(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("occurredAt", value);
    }
    /**
     * Sets the phone property value. Phone number associated with the event
     * @param value Value to set for the phone property.
     */
    public void setPhone(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("phone", value);
    }
    /**
     * Sets the properties property value. Event properties
     * @param value Value to set for the properties property.
     */
    public void setProperties(@jakarta.annotation.Nullable final EventInputProperties value) {
        this.backingStore.set("properties", value);
    }
    /**
     * Sets the subjectId property value. Canonical subject identifier
     * @param value Value to set for the subjectId property.
     */
    public void setSubjectId(@jakarta.annotation.Nullable final String value) {
        this.backingStore.set("subjectId", value);
    }
}
