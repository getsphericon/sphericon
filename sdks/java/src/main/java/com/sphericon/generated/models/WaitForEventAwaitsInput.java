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
 * Composed type wrapper for classes {@link AwaitedEventInput}, {@link AwaitedMessageInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class WaitForEventAwaitsInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link WaitForEventAwaitsInput} and sets the default values.
     */
    public WaitForEventAwaitsInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link WaitForEventAwaitsInput}
     */
    @jakarta.annotation.Nonnull
    public static WaitForEventAwaitsInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final WaitForEventAwaitsInput result = new WaitForEventAwaitsInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("event".equalsIgnoreCase(mappingValue)) {
                result.setAwaitedEventInput(new AwaitedEventInput());
            } else if ("message".equalsIgnoreCase(mappingValue)) {
                result.setAwaitedMessageInput(new AwaitedMessageInput());
            }
        }
        return result;
    }
    /**
     * Gets the AwaitedEventInput property value. Composed type representation for type {@link AwaitedEventInput}
     * @return a {@link AwaitedEventInput}
     */
    @jakarta.annotation.Nullable
    public AwaitedEventInput getAwaitedEventInput() {
        return this.backingStore.get("awaitedEventInput");
    }
    /**
     * Gets the AwaitedMessageInput property value. Composed type representation for type {@link AwaitedMessageInput}
     * @return a {@link AwaitedMessageInput}
     */
    @jakarta.annotation.Nullable
    public AwaitedMessageInput getAwaitedMessageInput() {
        return this.backingStore.get("awaitedMessageInput");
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
        if (this.getAwaitedEventInput() != null) {
            return this.getAwaitedEventInput().getFieldDeserializers();
        } else if (this.getAwaitedMessageInput() != null) {
            return this.getAwaitedMessageInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getAwaitedEventInput() != null) {
            writer.writeObjectValue(null, this.getAwaitedEventInput());
        } else if (this.getAwaitedMessageInput() != null) {
            writer.writeObjectValue(null, this.getAwaitedMessageInput());
        }
    }
    /**
     * Sets the AwaitedEventInput property value. Composed type representation for type {@link AwaitedEventInput}
     * @param value Value to set for the AwaitedEventInput property.
     */
    public void setAwaitedEventInput(@jakarta.annotation.Nullable final AwaitedEventInput value) {
        this.backingStore.set("awaitedEventInput", value);
    }
    /**
     * Sets the AwaitedMessageInput property value. Composed type representation for type {@link AwaitedMessageInput}
     * @param value Value to set for the AwaitedMessageInput property.
     */
    public void setAwaitedMessageInput(@jakarta.annotation.Nullable final AwaitedMessageInput value) {
        this.backingStore.set("awaitedMessageInput", value);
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
