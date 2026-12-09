package com.sphericon.generated.models;

import com.microsoft.kiota.serialization.ComposedTypeWrapper;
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
 * Composed type wrapper for classes {@link AwaitedEvent}, {@link AwaitedMessage}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitForEventAwaits implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitForEventAwaits} and sets the default values.
     */
    public WaitForEventAwaits() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitForEventAwaits}
     */
    @jakarta.annotation.Nonnull
    public static WaitForEventAwaits createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final WaitForEventAwaits result = new WaitForEventAwaits();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("event".equalsIgnoreCase(mappingValue)) {
                result.setAwaitedEvent(new AwaitedEvent());
            } else if ("message".equalsIgnoreCase(mappingValue)) {
                result.setAwaitedMessage(new AwaitedMessage());
            }
        }
        return result;
    }
    /**
     * Gets the AwaitedEvent property value. Composed type representation for type {@link AwaitedEvent}
     * @return a {@link AwaitedEvent}
     */
    @jakarta.annotation.Nullable
    public AwaitedEvent getAwaitedEvent() {
        return this.backingStore.get("awaitedEvent");
    }
    /**
     * Gets the AwaitedMessage property value. Composed type representation for type {@link AwaitedMessage}
     * @return a {@link AwaitedMessage}
     */
    @jakarta.annotation.Nullable
    public AwaitedMessage getAwaitedMessage() {
        return this.backingStore.get("awaitedMessage");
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
        if (this.getAwaitedEvent() != null) {
            return this.getAwaitedEvent().getFieldDeserializers();
        } else if (this.getAwaitedMessage() != null) {
            return this.getAwaitedMessage().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getAwaitedEvent() != null) {
            writer.writeObjectValue(null, this.getAwaitedEvent());
        } else if (this.getAwaitedMessage() != null) {
            writer.writeObjectValue(null, this.getAwaitedMessage());
        }
    }
    /**
     * Sets the AwaitedEvent property value. Composed type representation for type {@link AwaitedEvent}
     * @param value Value to set for the AwaitedEvent property.
     */
    public void setAwaitedEvent(@jakarta.annotation.Nullable final AwaitedEvent value) {
        this.backingStore.set("awaitedEvent", value);
    }
    /**
     * Sets the AwaitedMessage property value. Composed type representation for type {@link AwaitedMessage}
     * @param value Value to set for the AwaitedMessage property.
     */
    public void setAwaitedMessage(@jakarta.annotation.Nullable final AwaitedMessage value) {
        this.backingStore.set("awaitedMessage", value);
    }
    /**
     * Sets the backingStore property value. Stores model information.
     * @param value Value to set for the backingStore property.
     */
    public void setBackingStore(@jakarta.annotation.Nonnull final BackingStore value) {
        Objects.requireNonNull(value);
        this.backingStore = value;
    }
}
