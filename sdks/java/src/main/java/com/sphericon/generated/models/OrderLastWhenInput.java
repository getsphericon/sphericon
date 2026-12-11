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
 * Composed type wrapper for classes {@link MomentTestInput}, {@link WithinLastTestInput}
 */
@jakarta.annotation.Generated("com.microsoft.kiota")
public class OrderLastWhenInput implements BackedModel, ComposedTypeWrapper, Parsable {
    /**
     * Stores model information.
     */
    @jakarta.annotation.Nonnull
    protected BackingStore backingStore;
    /**
     * Instantiates a new {@link OrderLastWhenInput} and sets the default values.
     */
    public OrderLastWhenInput() {
        this.backingStore = BackingStoreFactorySingleton.instance.createBackingStore();
    }
    /**
     * Creates a new instance of the appropriate class based on discriminator value
     * @param parseNode The parse node to use to read the discriminator value and create the object
     * @return a {@link OrderLastWhenInput}
     */
    @jakarta.annotation.Nonnull
    public static OrderLastWhenInput createFromDiscriminatorValue(@jakarta.annotation.Nonnull final ParseNode parseNode) {
        Objects.requireNonNull(parseNode);
        final OrderLastWhenInput result = new OrderLastWhenInput();
        final ParseNode mappingValueNode = parseNode.getChildNode("kind");
        if (mappingValueNode != null) {
            final String mappingValue = mappingValueNode.getStringValue();
            if ("moment".equalsIgnoreCase(mappingValue)) {
                result.setMomentTestInput(new MomentTestInput());
            } else if ("withinLast".equalsIgnoreCase(mappingValue)) {
                result.setWithinLastTestInput(new WithinLastTestInput());
            }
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
        if (this.getMomentTestInput() != null) {
            return this.getMomentTestInput().getFieldDeserializers();
        } else if (this.getWithinLastTestInput() != null) {
            return this.getWithinLastTestInput().getFieldDeserializers();
        }
        return new HashMap<String, java.util.function.Consumer<ParseNode>>();
    }
    /**
     * Gets the MomentTestInput property value. Composed type representation for type {@link MomentTestInput}
     * @return a {@link MomentTestInput}
     */
    @jakarta.annotation.Nullable
    public MomentTestInput getMomentTestInput() {
        return this.backingStore.get("momentTestInput");
    }
    /**
     * Gets the WithinLastTestInput property value. Composed type representation for type {@link WithinLastTestInput}
     * @return a {@link WithinLastTestInput}
     */
    @jakarta.annotation.Nullable
    public WithinLastTestInput getWithinLastTestInput() {
        return this.backingStore.get("withinLastTestInput");
    }
    /**
     * Serializes information the current object
     * @param writer Serialization writer to use to serialize this model
     */
    public void serialize(@jakarta.annotation.Nonnull final SerializationWriter writer) {
        Objects.requireNonNull(writer);
        if (this.getMomentTestInput() != null) {
            writer.writeObjectValue(null, this.getMomentTestInput());
        } else if (this.getWithinLastTestInput() != null) {
            writer.writeObjectValue(null, this.getWithinLastTestInput());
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
     * Sets the MomentTestInput property value. Composed type representation for type {@link MomentTestInput}
     * @param value Value to set for the MomentTestInput property.
     */
    public void setMomentTestInput(@jakarta.annotation.Nullable final MomentTestInput value) {
        this.backingStore.set("momentTestInput", value);
    }
    /**
     * Sets the WithinLastTestInput property value. Composed type representation for type {@link WithinLastTestInput}
     * @param value Value to set for the WithinLastTestInput property.
     */
    public void setWithinLastTestInput(@jakarta.annotation.Nullable final WithinLastTestInput value) {
        this.backingStore.set("withinLastTestInput", value);
    }
}
